package tenant

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/x-thooh/thooh-admin/common/config"
)

// 三档隔离策略的名字。定义在这里而不是 modules/tenant：pkg 不许依赖 modules，
// 而 DB() 要按策略分派。modules/tenant 那边以别名的形式引用同一份值，避免两处漂移。
const (
	IsolationRow    = "row"
	IsolationSchema = "schema"
	IsolationDB     = "db"
)

// 三档隔离（D-35）的落地：row 用共享池 + 回调；schema/db 用**每租户一个池**。
//
// 为什么 schema 也要单独建池：MySQL 的 `USE` 是**连接级**状态，共享池里一条连接
// 上切了库，下一条请求拿到的还是那个库。所以「同实例、每租户一个 schema」在
// 应用侧就是「每租户一个连接池」，DSN 里换 dbname。
type strategy struct {
	isolation string
	dsn       string
}

var (
	poolMu sync.RWMutex
	// pools 只增不删：schema/db 策略下每租户一个池，进程生命周期内不回收。
	//
	// shortcut: 没有空闲回收，租户数量上到千级时这些池会一直占着连接与内存，
	// 需要时加一个按「最后访问时间」扫的 sweeper（顺带 Close 掉 sql.DB）。
	// 现在不做是因为开户是人工动作、租户数以百计之前这不是瓶颈；但它是计划里
	// 写过「要空闲回收」而实际没做的一条，记在这里而不是让它悄悄消失。
	pools  = map[string]*gorm.DB{} // 租户码 -> 该租户专属的连接池
	metaMu sync.RWMutex
	metas  = map[string]strategy{} // 租户码 -> 隔离策略与 DSN，进程内缓存
)

// 策略缓存的有效期：开户/改策略之后最迟这么久生效。
//
// WHY 不订阅变更：控制面的写入频率极低（开户是人工动作），而为一个改动加一套
// 通知机制会多一条可能出错的路。30 秒的延迟在这里可以接受。
const metaTTL = 30 * time.Second

var metaAt = map[string]time.Time{}

func loadStrategy(ctx context.Context, code string) (strategy, error) {
	metaMu.RLock()
	s, ok := metas[code]
	fresh := time.Since(metaAt[code]) < metaTTL
	metaMu.RUnlock()
	if ok && fresh {
		return s, nil
	}
	var row struct {
		Isolation string
		Dsn       string
	}
	// 控制面读：ctl_tenant 没有 tenant_id 列，按租户限定等于查不到
	err := Platform().WithContext(ctx).
		Raw("select isolation, coalesce(dsn,'') as dsn from ctl_tenant where code = ?", code).
		Scan(&row).Error
	if err != nil {
		return strategy{}, fmt.Errorf("查租户 %q 的隔离策略失败：%w", code, err)
	}
	if row.Isolation == "" {
		return strategy{}, fmt.Errorf("租户 %q 不在 ctl_tenant 里：不知道该用哪种隔离", code)
	}
	s = strategy{isolation: row.Isolation, dsn: row.Dsn}
	metaMu.Lock()
	metas[code], metaAt[code] = s, time.Now()
	metaMu.Unlock()
	return s, nil
}

// perTenantDB 返回某租户专属的连接池。schema 用租户码当库名；db 用 ctl_tenant.dsn。
func perTenantDB(ctx context.Context, code string, s strategy) (*gorm.DB, error) {
	poolMu.RLock()
	db, ok := pools[code]
	poolMu.RUnlock()
	if ok {
		return db, nil
	}

	dsn := s.dsn
	if s.isolation == IsolationSchema {
		// 同一个实例，只换库名：**租户码就是库名**。不加前缀是刻意的——
		// 前缀一旦定成什么，就多一条「前缀配错了」的故障面，而库名本来就该一眼看出是谁。
		p := config.Database.Primary
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			p.UserName, p.Password, p.Host, p.Port, code)
	}
	if dsn == "" {
		return nil, fmt.Errorf("租户 %q 用 %s 策略但 ctl_tenant.dsn 是空的", code, s.isolation)
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
		// 关闭自动 ping：建池不该在请求路径上阻塞，连不上由第一次查询报错
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("租户 %q 的连接池建不起来（%s）：%w", code, s.isolation, err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(config.Database.MaxOpenConn)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}
	install(db) // 回调照装：物理隔离之下 tenant_id 仍要正确

	poolMu.Lock()
	pools[code] = db
	poolMu.Unlock()
	return db, nil
}

// ForTenant 给迁移这类「按租户跑一遍」的场景用：拿到某个租户专属的池。
//
// 与 DB(ctx) 的区别：它不要求 ctx 里有租户，租户码是显式传的——
// `make migrate-tenant TENANT=acme` 就是这么来的。
func ForTenant(ctx context.Context, code string) (*gorm.DB, error) {
	s, err := loadStrategy(ctx, code)
	if err != nil {
		return nil, err
	}
	if s.isolation == IsolationRow {
		// row 策略的租户不另建池：它就在主库的主池里
		return Platform().WithContext(WithContext(ctx, code)), nil
	}
	return perTenantDB(ctx, code, s)
}
