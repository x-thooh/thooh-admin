package meta

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/x-thooh/thooh-admin/common/config"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// T-59 的停机条件：一个 tool_form 资源在不改代码的前提下可增删改查。
//
// 没有 THOOH_TEST_MYSQL 就 Skip（跳过的不是通过）。环境准备：
// 库里已有 thooh-go.sql 导出的表（demo_single 用来当目标表）。
func loadTestDB(t *testing.T) {
	t.Helper()
	port := os.Getenv("THOOH_TEST_MYSQL")
	pw := os.Getenv("THOOH_TEST_MYSQL_PW")
	if port == "" || pw == "" {
		t.Skip("没有 THOOH_TEST_MYSQL / THOOH_TEST_MYSQL_PW：这条用例没跑，不是通过")
	}
	file := filepath.Join(t.TempDir(), "config.yaml")
	text := "database:\n  primary:\n    host: 127.0.0.1\n    port: \"" + port + "\"\n" +
		"    username: root\n    password: " + pw + "\n    dbname: thooh-go\n" +
		"  secondary:\n    enabled: false\n  max_idle_conn: 2\n  max_open_conn: 4\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatalf("写测试配置失败：%v", err)
	}
	config.InitAppConfig(file)
}

// engine 造一个只挂 meta 模块的引擎，并注入租户上下文。
//
// 用中间件把租户塞进 request 的 ctx，与线上 tenant.Resolve() 做的事一样——
// 这里不引 Resolve 是为了不依赖 header/子域，测试只关心「ctx 里有租户」。
func engine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(apptenant.WithContext(c.Request.Context(), "default"))
		c.Next()
	})
	Init(e)
	return e
}

func call(t *testing.T, e *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf *bytes.Buffer
	if body != nil {
		b, _ := json.Marshal(body)
		buf = bytes.NewBuffer(b)
	} else {
		buf = bytes.NewBuffer(nil)
	}
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}

func TestMetaResourceCrud(t *testing.T) {
	loadTestDB(t)
	db := apptenant.Platform()
	ctx := apptenant.WithContext(context.Background(), "default")

	const formId = int64(7900005900001)
	const rowId = 7900005900011
	rule := `{"table":"demo_single","key":"id","columns":[{"name":"id","type":"int"},{"name":"name"},{"name":"notes"}]}`

	cleanup := func() {
		_ = db.Exec("delete from tool_form where id = ?", formId).Error
		_ = db.Exec("delete from demo_single where id = ?", rowId).Error
	}
	cleanup()
	t.Cleanup(cleanup)

	// 只插一行元数据：没有改任何代码
	if err := db.WithContext(ctx).Exec(
		"insert into tool_form (id,name,avtag,crtim,frule,tenant_id) values (?,?,?,NOW(6),?,?)",
		formId, "probe", 1, rule, "default").Error; err != nil {
		t.Fatalf("建元数据失败：%v", err)
	}

	e := engine()

	// 增
	if w := call(t, e, "POST", "/meta/probe", map[string]any{
		"id": rowId, "name": "探针", "notes": "由元数据生成",
	}); w.Code != 200 {
		t.Fatalf("新增失败：%d %s", w.Code, w.Body.String())
	}
	// 查列表
	w := call(t, e, "GET", "/meta/probe", nil)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("探针")) {
		t.Fatalf("列表里没有刚建的记录：%d %s", w.Code, w.Body.String())
	}
	// 查单条
	if w := call(t, e, "GET", "/meta/probe/7900005900011", nil); w.Code != 200 {
		t.Fatalf("查单条失败：%d %s", w.Code, w.Body.String())
	}
	// 改
	if w := call(t, e, "PUT", "/meta/probe/7900005900011", map[string]any{
		"notes": "改过了",
	}); w.Code != 200 {
		t.Fatalf("更新失败：%d %s", w.Code, w.Body.String())
	}
	var got string
	if err := db.Raw("select notes from demo_single where id = ?", rowId).Scan(&got).Error; err != nil {
		t.Fatalf("读回失败：%v", err)
	}
	if got != "改过了" {
		t.Fatalf("更新没生效，读回 %q", got)
	}
	// 删
	if w := call(t, e, "DELETE", "/meta/probe/7900005900011", nil); w.Code != 200 {
		t.Fatalf("删除失败：%d %s", w.Code, w.Body.String())
	}
	var n int64
	if err := db.Table("demo_single").Where("id = ?", rowId).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("删完还剩 %d 行（err=%v）", n, err)
	}

	// 白名单外的列必须被忽略：frule 没写 avtag，写它就不该生效
	if w := call(t, e, "POST", "/meta/probe", map[string]any{
		"id": rowId + 1, "name": "x", "avtag": 0,
	}); w.Code != 200 {
		t.Fatalf("插入失败：%d %s", w.Code, w.Body.String())
	}
	t.Cleanup(func() { _ = db.Exec("delete from demo_single where id = ?", rowId+1).Error })
	var avtag *int
	if err := db.Raw("select avtag from demo_single where id = ?", rowId+1).Scan(&avtag).Error; err != nil {
		t.Fatalf("读 avtag 失败：%v", err)
	}
	if avtag != nil && *avtag == 0 {
		t.Fatal("白名单外的列被写进去了：元数据的列白名单没有生效")
	}
}
