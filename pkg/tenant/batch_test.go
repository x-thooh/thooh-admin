package tenant

import (
	"context"
	"testing"
)

// probe 映射 sys_actor（id varchar(36)、name、type、tenant_id），
// 用它验批量写入——真实代码里 modules/sys/role 用 CreateInBatches 写
// sys_role_actor / sys_role_menu / sys_role_api，走的是同一条路径。
type probe struct {
	Id       string `gorm:"column:id;primaryKey"`
	Name     string `gorm:"column:name"`
	Type     int    `gorm:"column:type"`
	TenantId string `gorm:"column:tenant_id;type:varchar(32)"`
}

func (probe) TableName() string { return "sys_actor" }

// 批量写入必须给每一行都填租户。
//
// CreateInBatches 传的是**切片**，而 gorm 回调里的 tx.Statement.ReflectValue 也是切片；
// 只对「值」做 field.Set 不会逐元素生效——那些行会落到库默认值 'default'。
// 那就是「acme 租户创建的参与者，归属写成了 default」：跨租户的数据错误。
func TestBatchCreateFillsTenantForEveryRow(t *testing.T) {
	loadTestDB(t)
	ctx := WithContext(context.Background(), "acme")

	_ = Platform().Exec("delete from ctl_tenant where code = 'acme'")
	if err := Platform().Exec(
		"insert into ctl_tenant (code,name,isolation,status,crtim) values ('acme','乙租户','row','active',NOW(6))").Error; err != nil {
		t.Fatalf("建租户失败：%v", err)
	}
	t.Cleanup(func() {
		_ = Platform().Exec("delete from sys_actor where id like 't-batch-%'").Error
		_ = Platform().Exec("delete from ctl_tenant where code = 'acme'").Error
	})

	rows := []probe{
		{Id: "t-batch-1", Name: "a", Type: 1},
		{Id: "t-batch-2", Name: "b", Type: 1},
		{Id: "t-batch-3", Name: "c", Type: 1},
	}
	if err := DB(ctx).CreateInBatches(&rows, 2).Error; err != nil {
		t.Fatalf("批量写入失败：%v", err)
	}

	var got []probe
	if err := Platform().Raw("select id, tenant_id from sys_actor where id like 't-batch-%' order by id").Scan(&got).Error; err != nil {
		t.Fatalf("读回失败：%v", err)
	}
	if len(got) != 3 {
		t.Fatalf("写进去 %d 行，期望 3 行", len(got))
	}
	for _, r := range got {
		if r.TenantId != "acme" {
			t.Fatalf("行 %s 的 tenant_id 是 %q，期望 acme：批量写入丢了租户", r.Id, r.TenantId)
		}
	}
}
