package system

import (
	"context"
	"github.com/jinzhu/copier"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"gorm.io/gorm"
	"strconv"
	"time"
)

// SysRoles model：数据库字段
type SysRoles struct {
	TenantId          string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	RoleId            int       `json:"roleId" gorm:"column:id;primaryKey"`               //表示主键
	RoleName          string    `json:"roleName" gorm:"column:name"`
	RoleKey           string    `json:"roleKey" gorm:"-"`
	RoleSort          int       `json:"roleSort" gorm:"column:ornum"`
	DataScope         string    `json:"dataScope" gorm:"column:scope"`
	Status            bitx.Str  `json:"status" gorm:"column:avtag"`
	MenuCheckStrictly bool      `json:"menuCheckStrictly" gorm:"-"`
	DeptCheckStrictly bool      `json:"deptCheckStrictly" gorm:"-"`
	DelFlag           string    `json:"delFlag" gorm:"-"`
	CreateBy          string    `json:"createBy" gorm:"-"`
	CreateTime        time.Time `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy          string    `json:"updateBy" gorm:"-"`
	UpdateTime        time.Time `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark            string    `json:"remark" gorm:"column:notes"`
}

type SysRolesParam struct {
	RoleId            int       `json:"roleId" gorm:"column:id;primaryKey"` //表示主键
	RoleName          string    `json:"roleName" gorm:"column:name"`
	RoleKey           string    `json:"roleKey" gorm:"-"`
	RoleSort          int       `json:"roleSort" gorm:"column:ornum"`
	DataScope         string    `json:"dataScope" gorm:"column:scope"`
	Status            bitx.Str  `json:"status" gorm:"column:avtag"`
	MenuCheckStrictly bool      `json:"menuCheckStrictly" gorm:"-"`
	DeptCheckStrictly bool      `json:"deptCheckStrictly" gorm:"-"`
	DelFlag           string    `json:"delFlag" gorm:"-"`
	CreateBy          string    `json:"createBy" gorm:"-"`
	CreateTime        time.Time `json:"createTime" gorm:"column:crtim;type:datetime"`
	UpdateBy          string    `json:"updateBy" gorm:"-"`
	UpdateTime        time.Time `json:"updateTime" gorm:"column:uptim;type:datetime"`
	Remark            string    `json:"remark" gorm:"column:notes"`
	MenuIds           []int     `json:"menuIds"`
	DeptIds           []int     `json:"deptIds"`
}

// TableName 指定数据库表名称
func (SysRoles) TableName() string {
	return "sys_role"
}

func SelectRolePermissionByUserId(ctx context.Context, userId string) []SysRoles {
	var roles []SysRoles
	var sql = "select distinct r.* " +
		"from sys_role r " +
		"left join sys_role_actor ur on ur.rid = r.id " +
		"left join sys_user u on u.id = ur.aid " +
		"left join sys_org d on u.orgid = d.id " +
		"where 1=1"
	if userId != "" {
		if !IsTenantOwner(ctx, userId) {
			sql += " and ur.aid = '" + userId + "'"
		}
	}
	// 角色是租户数据：不限定的活，A 租户能看到 B 租户的角色
	sql += " and r.tenant_id = ?"
	err := tenant.DB(ctx).Raw(sql, tenant.Current(ctx)).Scan(&roles).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return roles
}

func buildRolePermissionByUserId(ctx context.Context, userId string) []string {
	var roles = SelectRolePermissionByUserId(ctx, userId)
	var roleNames []string
	for i := 0; i < len(roles); i++ {
		var role = roles[i]
		var roleName = role.RoleName
		roleNames = append(roleNames, roleName)
	}
	return roleNames
}

func GetRolePermission(ctx context.Context, user SysUser) []string {
	return GetRolePermissionById(ctx, user.UserId)
}

func GetRolePermissionById(ctx context.Context, userId string) []string {
	if IsTenantOwner(ctx, userId) {
		return []string{"admin"}
	} else {
		return buildRolePermissionByUserId(ctx, userId)
	}
}

func GetMenuPermission(ctx context.Context, user SysUser) []string {
	if IsTenantOwner(ctx, user.UserId) {
		return []string{"*:*:*"}
	} else {
		var permissions []string
		err := tenant.DB(ctx).Raw(`select distinct a.perm from sys_role_actor ra
			join sys_role r on r.id = ra.rid and r.avtag = 1
			join sys_role_api rpa on rpa.rid = r.id
			join sys_api a on a.id = rpa.aid and a.avtag = 1
			where ra.aid = ? and ra.tenant_id = ? and a.perm is not null order by a.perm`,
			user.UserId, tenant.Current(ctx)).
			Scan(&permissions).Error
		if err != nil {
			panic(R.FailResult(err))
		}
		return utils2.RemoveEmpty(permissions)
	}
}

func SelectRolesByUserName(ctx context.Context, userName string) string {
	var roles []SysRoles
	var result = ""
	err := tenant.DB(ctx).Raw("select distinct r.* "+
		"from sys_role r "+
		"left join sys_role_actor ur on ur.rid = r.id "+
		"left join sys_user u on u.id = ur.aid "+
		"left join sys_org d on u.orgid = d.id "+
		"WHERE u.username = ? and r.tenant_id = ?", userName, tenant.Current(ctx)).
		Scan(&roles).
		Error
	if err != nil {
		panic(R.FailResult(err))
	}
	if roles != nil {
		for i := range roles {
			sysRoles := roles[i]
			if i == 0 {
				result = sysRoles.RoleName
			} else {
				result += "," + sysRoles.RoleName
			}
		}
	}
	return result
}

// 分页查询
func SelectRoleList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysRoles := params.Other.(SysRoles)

	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysRoles
	var db = tenant.DB(ctx).Model(&rows).
		Select("distinct `sys_role`.*").
		Joins("left join sys_role_actor ur on ur.rid = `sys_role`.id").
		Joins("left join sys_user u on u.id = ur.aid").
		Joins("left join sys_org d on u.orgid = d.id")

	// 软删口径：DeleteRolesById 把行写成 avtag=0，列表默认要排掉（浏览器删角色实测）
	db.Where("`sys_role`.avtag = 1")
	var roleId = sysRoles.RoleId
	if roleId != 0 {
		db.Where("`sys_role`.id = ?", roleId)
	}

	var roleName = sysRoles.RoleName
	if roleName != "" {
		db.Where("`sys_role`.name like ?", "%"+roleName+"%")
	}

	var status = sysRoles.Status
	if status != "" {
		db.Where("`sys_role`.avtag = ?", status)
	}

	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		//Loc, _ := time.LoadLocation("Asia/Shanghai")
		//startTime1, _ := time.ParseInLocation("2006-01-02", beginTime, Loc)
		//endTime = endTime + " 23:59:59"
		//endTime1, _ := time.ParseInLocation(constants.TimeFormat, endTime, Loc)
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		db.Where("`sys_role`.crtim >= ?", startTime1)
		db.Where("`sys_role`.crtim <= ?", endTime1)
	}
	// WHY: 带 sys_role_actor/sys_user/sys_org 的 join 会把同一角色放大成多行，
	// 直接 Count(*) 得到的总数与 rows 对不上（浏览器角色页实测 共 9 条 / 实际 2 行）。
	// Count 必须在 Order 之前：DISTINCT 与「ORDER BY 列不在 SELECT 里」在 MySQL 8 会报 3065。
	// 用「按角色 id 分组后的子查询」计数：join 放大行数的问题在子查询里被 GROUP BY 消掉，
	// 且子查询里不带 ORDER BY，避开 MySQL 8 的 3065（DISTINCT 与 ORDER BY 列不在 SELECT）。
	sub := db.Session(&gorm.Session{}).Select("`sys_role`.id").Group("`sys_role`.id")
	if err := tenant.DB(ctx).Table("(?) AS t", sub).Count(&total).Error; err != nil {
		return tools.Fail()
	}
	db.Order("`sys_role`.ornum")
	if isPage {
		if err := db.Limit(pageSize).Offset(offset).Find(&rows).Error; err != nil {
			return tools.Fail()
		}
	} else {
		if err := db.Find(&rows).Error; err != nil {
			return tools.Fail()
		}
	}

	if rows == nil {
		return tools.Fail()
	} else {
		return tools.Success(rows, total)
	}
}

// 添加权限管理用户
func AddRolesByUser(ctx context.Context, user SysUserParm) {
	if err := addRolesByUser(tenant.DB(ctx), user); err != nil {
		panic(R.FailResult(err))
	}
}

// addRolesByUser 是 tx 版本：事务由调用方给，错误靠返回值传——不 panic。
// WHY 要 tx 版本：SaveUser 原来用 defer+recover 回删补偿（TXN001），补偿本身可能失败，
// 且「先提交用户行再回删」在并发下会露出半成品。原子性交给事务。
func addRolesByUser(tx *gorm.DB, user SysUserParm) error {
	roleIds := user.RoleIds
	userId := user.UserId
	if len(roleIds) == 0 {
		return nil
	}
	name := user.NickName
	if name == "" {
		name = user.UserName
	}
	if err := ensureActorTx(tx, userId, name); err != nil {
		return err
	}
	return insertRolesByUser(tx, userId, roleIds)
}

// ensureActor 保证 sys_actor 里有这一行。
// WHY: sys_role_actor.aid 与 sys_post_actor.aid 都有外键指向 sys_actor(id)（dump :785 / :722），
// 而在补这一行之前，全仓只读 sys_actor、没有一处写入：新建用户后绑定角色必然 1452，
// 且用户行已经提交，留下半成品（审计实测 POST /system/user 带 roleIds → 500 但 user/list 多出一行）。
// 下面这条 INSERT 就是那个缺失的写入方；岗位侧（AddPostByUser）还没有同款保证。
func ensureActor(ctx context.Context, userId, name string) error {
	return ensureActorTx(tenant.DB(ctx), userId, name)
}

func ensureActorTx(tx *gorm.DB, userId, name string) error {
	return tx.Exec(
		"INSERT INTO sys_actor (id, name, type) VALUES (?, ?, 2) ON DUPLICATE KEY UPDATE name = VALUES(name)",
		userId, name).Error
}

func InsertRolesByUser(ctx context.Context, userId string, roleIds []int) R.Result {
	if err := insertRolesByUser(tenant.DB(ctx), userId, roleIds); err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func insertRolesByUser(tx *gorm.DB, userId string, roleIds []int) error {
	var roless []SysUserRole
	for i := 0; i < len(roleIds); i++ {
		var roles = SysUserRole{
			UserId: userId,
			RoleId: roleIds[i],
		}
		roless = append(roless, roles)
	}
	if len(roless) == 0 {
		return nil // WHY: 没选角色时 Create 空切片会报 empty slice found（浏览器新增用户实测）
	}
	return tx.Create(&roless).Error
}

// 添加权限管理用户
func DeleteRolesByUser(ctx context.Context, userId []string) {
	err := tenant.DB(ctx).Exec("delete from sys_role_actor where aid in (?)", userId).Error
	if err != nil {
		panic(R.ReturnFailMsg("删除权限关联用户失败"))
	}
}

// 批量删除角色信息
func DeleteRolesById(ctx context.Context, roleId string, userId string) {
	roleIds := utils2.Split(roleId)
	for i := 0; i < len(roleIds); i++ {
		roleId := roleIds[i]
		roleIdStr := strconv.Itoa(roleId)
		//校验角色是否允许操作
		checkRoleAllowed(roleIdStr)
		//校验角色是否有数据权限
		checkRoleDataScope(ctx, roleIdStr, userId)
		role := FindRoleInfoById(ctx, roleIdStr)
		if countUserRoleByRoleId(ctx, roleIdStr) > 0 {
			panic(R.ReturnFailMsg(role.RoleName + "已分配,不能删除"))
		}
	}
	//删除角色与菜单关联
	DeleteRoleMenu(ctx, roleId)

	err := tenant.DB(ctx).Exec("update sys_role set avtag = 0 where id in (" + roleId + ")").Error
	if err != nil {
		panic(R.ReturnFailMsg("删除权限关联用户失败"))
	}
}

func FindRoleInfoById(ctx context.Context, roleId string) SysRoles {
	var role SysRoles
	err := tenant.DB(ctx).Where("id = ?", roleId).First(&role).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return role
}

// 校验角色是否有数据权限
func CheckRoleDataScope(ctx context.Context, roleId string) bool {
	var sql = baseSql + "where 1=1 AND r.id = " + roleId + " "
	sql += "order by r.ornum"
	var count int64
	err := tenant.DB(ctx).Raw(sql).Count(&count).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return count < 1
}

// 校验角色名称是否存在
func checkRoleNameUnique(ctx context.Context, roleName string) SysRoles {
	var role SysRoles
	var sql = baseSql + "where r.name = '" + roleName + "' limit 1"
	err := tenant.DB(ctx).Raw(sql).Scan(&role).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return role
}

// 校验角色key是否存在
func checkRoleKeyUnique(roleKey string) SysRoles {
	var role SysRoles
	_ = roleKey
	// dump 的 sys_role 无 role_key 列，不做 key 唯一性校验
	return role
}

// 校验角色是否允许操作
func checkRoleAllowed(roleId string) {
	if roleId != "" && "1" == roleId {
		panic(R.ReturnFailMsg("不允许操作超级管理员角色"))
	}
}

func countUserRoleByRoleId(ctx context.Context, roleId string) int {
	sql := "select count(1) from sys_role_actor where rid=" + roleId
	var count int
	err := tenant.DB(ctx).Raw(sql).Scan(&count).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return count
}

// 校验角色是否有数据权限
func checkRoleDataScope(ctx context.Context, roleId string, userId string) {
	if !IsTenantOwner(ctx, userId) {
		var sql = baseSql + "where 1=1 AND r.id = " + roleId + " " + "order by r.ornum"
		var list []SysRoles
		err := tenant.DB(ctx).Raw(sql).Scan(&list).Error
		if err != nil {
			panic(R.FailResult(err))
		}
		if len(list) < 1 {
			panic(R.ReturnFailMsg("没有权限访问角色数据！"))
		}
	}
}

const baseSql = "select distinct r.id, r.name, r.ornum, r.scope, " +
	"r.avtag, r.crtim, r.notes " +
	"from sys_role r " +
	"left join sys_role_actor ur on ur.rid = r.id " +
	"left join sys_user u on u.id = ur.aid " +
	"left join sys_org d on u.orgid = d.id "

func SaveRole(ctx context.Context, roles SysRolesParam) R.Result {
	/*角色名称已存在*/
	roleName := roles.RoleName
	var role = checkRoleNameUnique(ctx, roleName)
	if role.RoleId != 0 {
		return R.ReturnFailMsg("新增角色'" + role.RoleName + "'失败，角色名称已存在")
	}
	/*角色权限已存在*/
	roleKey := roles.RoleKey
	role = checkRoleKeyUnique(roleKey)
	if role.RoleId != 0 {
		return R.ReturnFailMsg("新增角色'" + role.RoleName + "'失败，角色权限已存在")
	}
	//数据范围（1：全部数据权限 2：自定数据权限 3：本部门数据权限 4：本部门及以下数据权限）
	roles.DataScope = "2"
	roles.DelFlag = "0"
	// WHY: sys_role.id 是 bigint 且无自增，不给值就 1364（浏览器新增角色实测）
	roles.RoleId = int(newRoleId())
	if roles.Status == "" {
		roles.Status = "0" // RuoYi 口径 0=正常
	}
	err := tenant.DB(ctx).Model(&SysRoles{}).Create(&roles).Error
	if err != nil {
		return R.FailResult(err)
	}
	insertRoleMenu(ctx, roles)
	return R.ReturnSuccess("操作成功")
}

func insertRoleMenu(ctx context.Context, roles SysRolesParam) {
	menuIds := roles.MenuIds
	if menuIds == nil || len(menuIds) == 0 {
		return
	}
	var roleMenu []SysRoleMenu
	for i := 0; i < len(menuIds); i++ {
		menuId := menuIds[i]
		roleId := roles.RoleId
		roleMenu = append(roleMenu, SysRoleMenu{RoleId: roleId, MenuId: menuId})
	}
	err := tenant.DB(ctx).Model(&SysRoleMenu{}).Create(&roleMenu).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}

/*更新*/
func UploadRole(ctx context.Context, rolesParam SysRolesParam, userId string) R.Result {
	//校验角色是否允许操作
	checkRoleAllowed(strconv.Itoa(rolesParam.RoleId))
	/*校验角色是否有数据权限*/
	checkRoleDataScope(ctx, strconv.Itoa(rolesParam.RoleId), userId)
	/*角色名称已存在*/
	roleName := rolesParam.RoleName
	var role = checkRoleNameUnique(ctx, roleName)
	if role.RoleId != 0 && rolesParam.RoleId != role.RoleId {
		return R.ReturnFailMsg("新增角色'" + role.RoleName + "'失败，角色名称已存在")
	}
	/*角色权限已存在*/
	roleKey := rolesParam.RoleKey
	role = checkRoleKeyUnique(roleKey)
	if role.RoleId != 0 && rolesParam.RoleId != role.RoleId {
		return R.ReturnFailMsg("新增角色'" + role.RoleName + "'失败，角色权限已存在")
	}

	var roles SysRoles
	err := copier.Copy(&roles, rolesParam)
	if err != nil {
		return R.FailResult(err)
	}

	if roles.RoleId == 0 {
		// WHY: sys_role.id 是 bigint 且无自增；原来一律走 Updates(where rid=0) 更新 0 行，
		// 新增角色静默不落库（浏览器新增角色实测报 1364 id 无默认值）。
		roles.RoleId = int(newRoleId())
		roles.Status = "0" // RuoYi 口径 0=正常，bitx.Str 会翻成 bit 1
		if err := tenant.DB(ctx).Create(&roles).Error; err != nil {
			return R.FailResult(err)
		}
	} else {
		err = tenant.DB(ctx).Model(&SysRoles{}).
			Where("id = ?", roles.RoleId).
			Updates(&roles).Error
		if err != nil {
			return R.FailResult(err)
		}
	}
	// 删除角色与菜单关联
	DeleteRoleMenuByRoleId(ctx, strconv.Itoa(roles.RoleId))
	//新增角色菜单信息
	insertRoleMenu(ctx, rolesParam)
	// 更新缓存用户权限
	return R.ReturnSuccess("操作成功")
}

func PutDataScope(ctx context.Context, rolesParam SysRolesParam, userId string) R.Result {
	/*校验角色是否允许操作*/
	checkRoleAllowed(strconv.Itoa(rolesParam.RoleId))
	/*校验角色是否有数据权限*/
	checkRoleDataScope(ctx, strconv.Itoa(rolesParam.RoleId), userId)
	/*修改角色信息*/
	err := tenant.DB(ctx).Model(&SysRoles{}).Where("id", rolesParam.RoleId).Updates(&rolesParam).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func ChangeRoleStatus(ctx context.Context, rolesParam SysRoles, userId string) R.Result {
	/*校验角色是否允许操作*/
	checkRoleAllowed(strconv.Itoa(rolesParam.RoleId))
	/*校验角色是否有数据权限*/
	checkRoleDataScope(ctx, strconv.Itoa(rolesParam.RoleId), userId)
	err := tenant.DB(ctx).Updates(&rolesParam).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func GetRoleOptionSelect(ctx context.Context) R.Result {
	var sql = baseSql + "where 1=1 "
	sql += "order by r.ornum"
	var rols []SysRoles
	err := tenant.DB(ctx).Raw(sql).Scan(&rols).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess(rols)
}

func GetAllocatedList(ctx context.Context, params tools.SearchTableDataParam) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysUser := params.Other.(SysUserParm)
	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysUser

	sql := "select distinct u.* " +
		"from sys_user u left join sys_org d on u.orgid = d.id " +
		"left join sys_role_actor ur on u.id = ur.aid " +
		"left join sys_role r on r.id = ur.rid " +
		"where r.id = " + strconv.Itoa(sysUser.RoleId)

	var userNmae = sysUser.UserName
	if userNmae != "" {
		sql += "AND u.username like concat('%', " + userNmae + ", '%')"
	}
	var phonenumber = sysUser.Phonenumber
	if phonenumber != "" {
		sql += "AND u.monum like concat('%', " + phonenumber + ", '%')"
	}
	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		sql += "AND u.crtim >= " + startTime1.String()
		sql += "AND u.crtim <= " + endTime1.String()
	}
	var db = tenant.DB(ctx).Model(&rows)
	if err := db.Count(&total).Error; err != nil {
		return tools.Fail()
	}

	if err := db.Raw(sql).Limit(pageSize).Offset(offset).Find(&rows).Error; err != nil {
		return tools.Fail()
	}

	if rows == nil {
		return tools.Fail()
	} else {
		return tools.Success(rows, total)
	}
}

func GetUnAllocatedList(ctx context.Context, params tools.SearchTableDataParam) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysUser := params.Other.(SysUserParm)
	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysUser

	sql := "select distinct u.* " +
		"from sys_user u left join sys_org d on u.orgid = d.id " +
		"left join sys_role_actor ur on u.id = ur.aid " +
		"left join sys_role r on r.id = ur.rid " +
		"where (r.id != " + strconv.Itoa(sysUser.RoleId) + " or r.id IS NULL) " +
		"and u.id not in (select u.id from sys_user u inner join sys_role_actor ur on u.id = ur.aid and ur.rid = " + strconv.Itoa(sysUser.RoleId) + ") "

	var userNmae = sysUser.UserName
	if userNmae != "" {
		sql += "AND u.username like concat('%', " + userNmae + ", '%')"
	}
	var phonenumber = sysUser.Phonenumber
	if phonenumber != "" {
		sql += "AND u.monum like concat('%', " + phonenumber + ", '%')"
	}
	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		sql += "AND u.crtim >= " + startTime1.String()
		sql += "AND u.crtim <= " + endTime1.String()
	}
	var db = tenant.DB(ctx).Model(&rows)
	if err := db.Count(&total).Error; err != nil {
		return tools.Fail()
	}

	if err := db.Raw(sql).Limit(pageSize).Offset(offset).Find(&rows).Error; err != nil {
		return tools.Fail()
	}

	if rows == nil {
		return tools.Fail()
	} else {
		return tools.Success(rows, total)
	}
}

func CancelRole(ctx context.Context, userId string, roleId int) R.Result {
	err := tenant.DB(ctx).Exec("delete from sys_role_actor where aid = ? and rid = ?", userId, roleId).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func CancelAllRole(ctx context.Context, roleId string, userIds string) R.Result {
	sql := "delete from sys_role_actor where rid=" + roleId + " and aid in ( " + userIds + " )"
	err := tenant.DB(ctx).Exec(sql).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func SelectRoleAll(ctx context.Context, roleId string, userIdStr string, userId string) R.Result {
	checkRoleDataScope(ctx, roleId, userId)
	/*批量插入*/
	var userRoles []SysUserRole
	var userIds = utils2.SplitStr(userIdStr)
	for i := 0; i < len(userIds); i++ {
		id := userIds[i]
		userRoles = append(userRoles, SysUserRole{RoleId: utils2.GetInterfaceToInt(roleId), UserId: id})
	}
	for _, ur := range userRoles {
		if err := ensureActor(ctx, ur.UserId, ""); err != nil {
			panic(R.FailResult(err))
		}
	}
	err := tenant.DB(ctx).Model(&SysUserRole{}).Create(&userRoles).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

// newRoleId 给 sys_role 造主键。WHY: 该表 id 是 bigint 且没有 auto_increment，
// 不自己给值就会报 1364 Field 'id' doesn't have a default value（浏览器新增角色实测）。
func newRoleId() int64 {
	return time.Now().UnixNano() / 1000
}
