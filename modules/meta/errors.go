package meta

import "errors"

// errNoColumn 是「请求体里没有一个字段落在白名单里」。
//
// 单独一个错误变量而不是内联 fmt.Errorf：调用方与用例都要能判断这一种失败，
// 而「字段都不在白名单」与「SQL 出错」是两回事。
var errNoColumn = errors.New("请求体里没有一个字段在 frule 声明的列白名单里")
