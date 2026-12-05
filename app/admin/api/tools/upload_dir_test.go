package tools

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestSaveUploadedFileCreatesMountDir 钉住一件被断言说错的事实：
// `r.Static("/profile", "./static/images")` 的目标目录不存在时，**那条路由不是死的**——
// gin 的 `Context.SaveUploadedFile` 内部会 `os.MkdirAll(filepath.Dir(dst), 0750)`，
// 首次上传就把目录建出来，之后 `/profile/<文件>` 就能正常取到。
//
// 为什么要有这个测试：`STL006` 一直用「这条路由是死的」描述该目录缺席，而那是假的
// （断言说谎比没有断言更坏）。这条测试把 gin 的行为钉在这里，谁把上传改成别的方式、
// 或升级 gin 后 MkdirAll 没了，这里先红。
func TestSaveUploadedFileCreatesMountDir(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 目标目录刻意不存在：模拟仓库刚检出、一次上传都还没发生
	root := t.TempDir()
	dst := filepath.Join(root, "static", "images", "probe.txt")
	if _, err := os.Stat(filepath.Dir(dst)); !os.IsNotExist(err) {
		t.Fatalf("前置条件不成立：%s 已经存在", filepath.Dir(dst))
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "probe.txt")
	if err != nil {
		t.Fatalf("造 multipart 失败：%v", err)
	}
	if _, err := part.Write([]byte("hello")); err != nil {
		t.Fatalf("写 multipart 失败：%v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 multipart 失败：%v", err)
	}

	req := httptest.NewRequest("POST", "/common/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(32 << 20); err != nil {
		t.Fatalf("解析 multipart 失败：%v", err)
	}
	file, header, err := req.FormFile("file")
	if err != nil {
		t.Fatalf("取不到上传文件：%v", err)
	}
	defer file.Close()

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	if err := ctx.SaveUploadedFile(header, dst); err != nil {
		t.Fatalf("SaveUploadedFile 失败：%v", err)
	}

	if _, err := os.Stat(filepath.Dir(dst)); err != nil {
		t.Fatalf("目录没有被建出来（%v）：那 STL006 的「死路由」说法才成立，本测试应当失败", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "hello" {
		t.Fatalf("落盘内容不对：%q（%v）", got, err)
	}
}
