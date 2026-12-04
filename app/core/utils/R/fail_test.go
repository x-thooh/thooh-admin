package R

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// 这三条守的是同一件事：**原始错误不许出现在响应体里**。它们是 ERR001 的单测侧对照——
// 断言能证明「代码里没有 err.Error()」，只有这里能证明「就算有，客户端也看不到」。
func TestFailErrDoesNotLeakRawError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	raw := `dial tcp 10.0.3.7:6379: connect: connection refused`
	FailErr(ctx, errors.New(raw))

	var got Result
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("响应不是 Result：%v（%s）", err, rec.Body.String())
	}
	if strings.Contains(got.Msg, "10.0.3.7") || strings.Contains(got.Msg, "redis") {
		t.Fatalf("原始错误进了响应：%q", got.Msg)
	}
	if got.Code != 500 {
		t.Fatalf("code = %d，期望 500（前端按 code 取文案，改了就静默）", got.Code)
	}
}

// FailParam 与 FailErr 必须给不同文案：同一句话盖住「你改请求」和「过会儿再试」，
// 用户不知道该改自己还是改环境。
func TestFailParamAndFailErrDiffer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	read := func(fn func(*gin.Context, error)) Result {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		fn(ctx, errors.New("boom"))
		var got Result
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		return got
	}
	if read(FailParam).Msg == read(FailErr).Msg {
		t.Fatal("FailParam 与 FailErr 的文案相同：请求错与环境错分不开")
	}
}

// panic 路径走 Recover，它把 R.Result 原样回给客户端，所以 FailResult 也不能带原始错误。
func TestFailResultDoesNotLeakRawError(t *testing.T) {
	got := FailResult(errors.New("sql: no rows in result set"))
	if strings.Contains(got.Msg, "sql") || strings.Contains(got.Msg, "rows") {
		t.Fatalf("原始错误进了 Result：%q", got.Msg)
	}
}
