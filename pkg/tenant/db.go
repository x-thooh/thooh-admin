package tenant

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/x-thooh/thooh-admin/pkg/mysql"
)

// ErrNoTenant 表示 ctx 里没有租户。
//
// 它是「不许回落」这条规则的载体：拿不到租户时返回的 DB 句柄必定带着这个错误，
// 任何查询都会失败——绝不回落到主库、也绝不静默地跨租户读。
var ErrNoTenant = errors.New("tenant: 上下文里没有租户")

type ctxKey struct{}

// WithContext 把租户码放进 ctx。中间件在解析出归属后调它。
func WithContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// FromContext 取出租户码。第二个返回值是「有没有」，不是「空不空」——
// 空字符串是非法值，不应该被当成默认租户悄悄放过去。
func FromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(ctxKey{}).(string)
	if !ok || id == "" {
		return "", false
	}
	return id, true
}

// Current 只取租户码，取不到给空串。
//
// 给「SQL 里要一个绑定参数」的场景用：那时调用方不需要判断有没有租户——
// 空串匹配不到任何行，而 tenant.DB(ctx) 已经把 ErrNoTenant 挂上了。
func Current(ctx context.Context) string {
	id, _ := FromContext(ctx)
	return id
}

// DB 返回绑定了租户的 *gorm.DB。
//
// 为什么返回值只有一个：调用方有 254 处，逐个处理 error 会让每一处多四行，而真正要保证的
// 只有一件事——**越权不能静默发生**。ctx 里没有租户时这里返回的句柄带着 ErrNoTenant，
// 后续任何链式调用都会失败，效果与返回 error 相同，调用点却不用改。
//
// 为什么不用 panic：这是请求路径上的正常失败态（中间件没装、系统任务没给身份），
// panic 会被 gin.Recovery 吞成 500，看起来像服务器崩了。
//
// 注意：本函数需要真实连接句柄（mysql.MysqlDb 连不上会直接退出进程），
// 所以它没有单测；能测的是 WithContext/FromContext 的往返，见 db_test.go。
func DB(ctx context.Context) *gorm.DB {
	code, ok := FromContext(ctx)
	if !ok || code == "" {
		db := mysql.MysqlDb().WithContext(ctx)
		db.AddError(ErrNoTenant)
		return db
	}
	s, err := loadStrategy(ctx, code)
	if err != nil {
		// 策略读不到也走「带错误的句柄」：查询全失败，绝不回落到主库去读别人的数据
		db := mysql.MysqlDb().WithContext(ctx)
		db.AddError(err)
		return db
	}
	if s.isolation != IsolationRow {
		db, err := perTenantDB(ctx, code, s)
		if err != nil {
			d := mysql.MysqlDb().WithContext(ctx)
			d.AddError(err)
			return d
		}
		return db.WithContext(ctx)
	}
	db := mysql.MysqlDb().WithContext(ctx)
	// 回调只装一次：装好之后，凡是有 tenant_id 列的 model 都会被自动限定
	install(db)
	return db
}

// Platform 返回不绑租户的句柄，只给平台资产表用（sys_api、sys_api_rule、sys_menu、mon_job）
// 与启动期的加载逻辑。
//
// 这些表随**代码版本**走、不随租户走（decisions D-42），所以它们没有 tenant_id 列，
// 按租户限定反而查不到。业务表用它是错的——那等于跨租户读写，属于越权。
// 之所以还留一个具名入口而不是让调用方直接摸 mysql.MysqlDb()：具名的可以被 grep 出来逐条审，
// 裸句柄不行。
func Platform() *gorm.DB { return mysql.MysqlDb() }
