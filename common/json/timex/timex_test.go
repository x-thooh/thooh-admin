package timex

import (
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// timex.Time 必须自己声明列类型。
//
// 不声明的话 AutoMigrate 退回 longtext：一次 `make migrate-tenant` 把 61 个时间列从
// datetime(6) 改成 longtext，而「迁移成功」的日志不会提这件事。这条用例钉住声明本身，
// 不依赖真库——它要挡的是「有人删掉 GormDBDataType 觉得没用」。
func TestGormDBDataTypeIsDateTime(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{
		// 空 DSN：SkipInitializeWithVersion 让它不连库，这里只要 Dialector.Name()
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("建 dry-run DB 失败：%v", err)
	}
	if got := (Time{}).GormDBDataType(db, nil); got != "datetime(6)" {
		t.Fatalf("mysql 下应给 datetime(6)，实际 %q——列会被 AutoMigrate 改成 longtext", got)
	}
}

// 写库的形态必须与 datetime(6) 相容：带毫秒、不带时区。
func TestValueIsDatetimeLiteral(t *testing.T) {
	v, err := Time{}.Value()
	if err != nil {
		t.Fatalf("Value 出错：%v", err)
	}
	s, _ := v.(string)
	if len(s) != len("2006-01-02 15:04:05.000") {
		t.Fatalf("写入形态 %q 不是 datetime(6) 的字面量（长度 %d）", s, len(s))
	}
}
