package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/x-thooh/thooh-admin/common/config"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// UIS001：契约的形状必须稳定。判据是 golden fixture，不是「看起来对」。
//
// 前端源码不在本仓（矩阵 B1），所以本仓能钉住的只有形状：加一列、改一个键、
// 少一段 perms，这里就红。要改契约就 -update 生成新 fixture 并一起提交——
// 那一步是**有意的变更**，而不是某次重构的副产品。
var update = flag.Bool("update", false, "重新生成 tests/ui-schema/*.json")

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

var unsafe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// 文件名带原始资源的短哈希：19 个 comp 里有几对在「抹掉非字母数字」这一步会撞车
// （`./sys/a/b` 与 `./sys/a-b` 都变成 `_sys_a_b`），撞了就会有两个资源共用一个 fixture，
// 那是「看起来 17 个文件其实 19 个资源」的假绿。
func fixturePath(resource string) string {
	sum := sha256.Sum256([]byte(resource))
	return filepath.Join("..", "..", "tests", "ui-schema",
		unsafe.ReplaceAllString(resource, "_")+"-"+hex.EncodeToString(sum[:])[:8]+".json")
}

func TestUISchemaGolden(t *testing.T) {
	loadTestDB(t)
	ctx := apptenant.WithContext(context.Background(), "default")

	names, err := resources(ctx)
	if err != nil {
		t.Fatalf("查菜单资源失败：%v", err)
	}
	if len(names) == 0 {
		t.Fatal("一个资源都没查到：fixture 会变成「空对空」的假绿")
	}
	if *update {
		if err := os.MkdirAll(filepath.Join("..", "..", "tests", "ui-schema"), 0o755); err != nil {
			t.Fatalf("建目录失败：%v", err)
		}
	}

	for _, resource := range names {
		s, err := Build(ctx, resource)
		if err != nil {
			t.Fatalf("资源 %q 构造失败：%v", resource, err)
		}
		got, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			t.Fatalf("序列化失败：%v", err)
		}
		path := fixturePath(resource)
		if *update {
			if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil {
				t.Fatalf("写 fixture 失败：%v", err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("资源 %q 没有 fixture（%s）：跑 go test -update 生成并提交", resource, path)
		}
		if strings.TrimSpace(string(want)) != strings.TrimSpace(string(got)) {
			t.Fatalf("资源 %q 的契约变了：\n--- fixture ---\n%s\n--- 现在 ---\n%s\n"+
				"确属有意变更就 go test -update 并提交 diff", resource, want, got)
		}
	}
}
