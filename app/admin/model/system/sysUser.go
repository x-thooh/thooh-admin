package system

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"gorm.io/gorm"
)

// SysUser model：数据库字段
type SysUser struct {
	UserId       string     `json:"userId" gorm:"column:id;primaryKey"` //表示主键
	DeptId       string     `json:"deptId" gorm:"column:orgid"`
	UserName     string     `json:"userName" gorm:"column:username;type:varchar(32)"`
	TenantId     string     `json:"tenantId" gorm:"column:tenant_id;type:varchar(32);default:default"` // 租户码（见 pkg/tenant）
	NickName     string     `json:"nickName" gorm:"column:name"`
	UserType     string     `json:"userType" gorm:"column:type"`
	Email        string     `json:"email" gorm:"column:email;type:varchar(32)"`
	Phonenumber  string     `json:"phonenumber" gorm:"column:monum;type:varchar(16)"`
	Sex          string     `json:"sex" gorm:"column:gender"`
	Avatar       string     `json:"avatar" gorm:"column:avatar"`
	Password     string     `json:"password" gorm:"column:password"`
	Status       boolx.Bool `json:"status" gorm:"column:avtag"` // WHY: avtag 是 bit(1)，boolx 有 Scan/Value
	StatusFilter string     `json:"-" gorm:"-"`                 // 检索用的三态："" 不过滤、"0" 正常、"1" 停用
	DelFlag      string     `json:"delFlag" gorm:"-"`
	LoginIp      string     `json:"loginIp" gorm:"column:loip"`
	LoginDate    time.Time  `json:"loginDate" gorm:"column:lotim;type:datetime"`
	CreateBy     string     `json:"createBy" gorm:"-"`
	CreateTime   time.Time  `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy     string     `json:"updateBy" gorm:"-"`
	UpdateTime   time.Time  `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark       string     `json:"remark" gorm:"column:notes"`
}

type SysUserParm struct {
	UserId      string    `json:"userId" gorm:"column:id;primaryKey"` //表示主键
	DeptId      string    `json:"deptId" gorm:"column:orgid"`
	UserName    string    `json:"userName" gorm:"column:username"`
	NickName    string    `json:"nickName" gorm:"column:name"`
	UserType    string    `json:"userType" gorm:"column:type"`
	Email       string    `json:"email" gorm:"column:email"`
	Phonenumber string    `json:"phonenumber" gorm:"column:monum"`
	Sex         string    `json:"sex" gorm:"column:gender"`
	Avatar      string    `json:"avatar" gorm:"column:avatar"`
	Password    string    `json:"password" gorm:"column:password"`
	Status      string    `json:"status" gorm:"column:avtag"` // 请求/导出口径，RuoYi 的 0=正常
	DelFlag     string    `json:"delFlag" gorm:"-"`
	LoginIp     string    `json:"loginIp" gorm:"column:loip"`
	LoginDate   string    `json:"loginDate" gorm:"column:lotim;type:datetime"`
	Remark      string    `json:"remark" gorm:"column:notes"`
	CreateBy    string    `json:"createBy" gorm:"-"`
	CreateTime  time.Time `json:"createTime" gorm:"column:crtim;type:datetime"`
	UpdateBy    string    `json:"updateBy" gorm:"-"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:uptim;type:datetime"`
	DeptName    string    `json:"deptName,omitempty"`
	Leader      string    `json:"leader,omitempty"`
	PostIds     []string  `json:"postIds,omitempty"`
	RoleIds     []int     `json:"roleIds,omitempty"`
	RoleId      int       `json:"roleId,omitempty"`
}

type SysUserExcel struct {
	UserId      string    `json:"userId" gorm:"column:id;primaryKey"` //表示主键
	DeptId      string    `json:"deptId" gorm:"column:orgid"`
	UserName    string    `json:"userName" gorm:"column:username"`
	NickName    string    `json:"nickName" gorm:"column:name"`
	UserType    string    `json:"userType" gorm:"column:type"`
	Email       string    `json:"email" gorm:"column:email"`
	Phonenumber string    `json:"phonenumber" gorm:"column:monum"`
	Sex         string    `json:"sex" gorm:"column:gender"`
	Avatar      string    `json:"avatar" gorm:"column:avatar"`
	Password    string    `json:"password" gorm:"column:password"`
	Status      string    `json:"status" gorm:"column:avtag"` // 请求/导出口径，RuoYi 的 0=正常
	DelFlag     string    `json:"delFlag" gorm:"-"`
	LoginIp     string    `json:"loginIp" gorm:"column:loip"`
	LoginDate   time.Time `json:"loginDate" gorm:"column:lotim;type:datetime"`
	CreateBy    string    `json:"createBy" gorm:"-"`
	CreateTime  time.Time `json:"createTime" gorm:"column:crtim;type:datetime"`
	UpdateBy    string    `json:"updateBy" gorm:"-"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:uptim;type:datetime"`
	Remark      string    `json:"remark" gorm:"column:notes"`
	DeptName    string    `json:"deptName,omitempty"`
	Leader      string    `json:"leader,omitempty"`
}

// LoginParam 登录参数
type LoginParam struct {
	Code     string `json:"code"`
	Password string `json:"password"`
	UserName string `json:"username"`
	Uuid     string `json:"uuid"`
}

// Userparam 请求参数
type Userparam struct {
	NickName    string `json:"nickName"`
	UserName    string `json:"userName"`
	Phonenumber string `json:"phonenumber"`
	Email       string `json:"email" binding:"email" msg:"邮箱地址格式不正确"`
	Sex         string `json:"sex"`
}

// TableName 指定数据库表名称
func (SysUser) TableName() string {
	return "sys_user"
}

// IsAdmin 指定数据库表名称
// IsTenantOwner 判「这个用户是不是**本租户**的超管」。
//
// 原来的 IsAdmin 判的是 userId == "u1"：单租户下没问题，多租户下每个租户里都可能有一个
// u1，于是每个租户的第一个用户自动成了「超管」，而且它在任何租户里都成立。
// 现在判据来自控制面 ctl_tenant.owner_id——超管是那一行写明的，不是 id 长得像谁。
//
// 用裸 SQL 读控制面而不是 import modules/tenant：那个模块含 api.go，
// 从 model 层引它会触发 LAY002（跨层引模块本体）。
func IsTenantOwner(ctx context.Context, userId string) bool {
	if userId == "" {
		return false
	}
	tid := tenant.Current(ctx)
	if tid == "" {
		return false
	}
	var owner string
	err := tenant.Platform().WithContext(ctx).
		Raw("select owner_id from ctl_tenant where code = ?", tid).Scan(&owner).Error
	return err == nil && owner != "" && owner == userId
}

// IsExistUser 判断用户是否存在 返回bool类型
func IsExistUser(ctx context.Context, tid, loginName string) bool {
	var user SysUser
	err := tenant.DB(ctx).Where("tenant_id = ? AND username = ?", tid, loginName).First(&user).Error
	if err != nil {
		return false
	}
	return true
}

func IsExistUserByPhoneNumber(ctx context.Context, tid, phonenumber string) bool {
	var user SysUser
	err := tenant.DB(ctx).Where("tenant_id = ? AND monum = ?", tid, phonenumber).First(&user).Error
	if err != nil {
		return false
	}
	return true
}

func IsExistUserByEmail(ctx context.Context, tid, email string) bool {
	var user SysUser
	err := tenant.DB(ctx).Where("tenant_id = ? AND email = ?", tid, email).First(&user).Error
	if err != nil {
		return false
	}
	return true
}

// 登录用到
// FindUserByName 按租户 + 用户名查用户。
//
// 返回 error 而不是 panic：这是登录与导入路径上的正常失败态（用户不存在、库连不上），
// panic 会被 gin.Recovery 吞成 500，让「查不到人」看起来像「服务器崩了」。
func FindUserByName(ctx context.Context, tid, loginName string) (SysUser, error) {
	var user SysUser
	err := tenant.DB(ctx).Where("tenant_id = ? AND username = ?", tid, loginName).Find(&user).Error
	if err != nil {
		return user, fmt.Errorf("按租户 %q 的用户名 %q 查 sys_user 失败：%w", tid, loginName, err)
	}
	return user, nil
}

func FindUserById(ctx context.Context, id any) SysUser {
	var user SysUser
	var db = tenant.DB(ctx).Model(&user).
		Select("`sys_user`.*, d.name as dept_name, d.label as leader").
		Joins("left join sys_org d on d.id = `sys_user`.orgid")
	err := db.Where("`sys_user`.id = ?", fmt.Sprint(id)).First(&user).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	user.Password = ""
	return user
}

// 查找用户密码
func FindUserPassWordById(ctx context.Context, id any) string {
	var user SysUser
	var db = tenant.DB(ctx).Model(&user).
		Select("`sys_user`.*")
	err := db.Where("`sys_user`.id = ?", fmt.Sprint(id)).First(&user).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return user.Password
}

// 更新用户密码
func UploadUserPassWord(ctx context.Context, id any, password string) {
	userId := utils2.GetInterfaceToInt(id)
	err := tenant.DB(ctx).Exec("update sys_user set password = ? where id = ?", password, userId).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}

/*校验用户是否有数据权限*/
func CheckUserDataScope(ctx context.Context, userId string, useridP string) {
	if !IsTenantOwner(ctx, userId) {
		var param = tools.SearchTableDataParam{
			Other: SysUser{
				UserId: useridP,
			},
		}
		var row = SelectUserList(ctx, param, false)
		if row.Rows == nil {
			panic(R.ReturnFailMsg("没有权限访问用户数据！"))
		}
	}
}

func SelectUserList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysUser := params.Other.(SysUser)

	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysUser

	var db = tenant.DB(ctx).Model(&rows).
		Select("`sys_user`.*, d.name as dept_name, d.label as leader").
		Joins("left join sys_org d on d.id = `sys_user`.orgid")

	var userId = sysUser.UserId
	if userId != "" {
		db.Where("`sys_user`.id = ?", userId)
	}
	var deptId = sysUser.DeptId
	if deptId != "" {
		db.Where("`sys_user`.orgid = ? OR `sys_user`.orgid IN (SELECT t.id FROM sys_org t WHERE find_in_set(?, t.tier))", deptId, deptId)
	}

	var userName = sysUser.UserName
	if userName != "" {
		db.Where("`sys_user`.username like concat('%', ?, '%')", userName)
	}

	// WHY: DeleteUserById 把行写成 avtag=0（dump 没有单独的 del_flag 列），
	// 所以「已删除」和「已停用」在这张表里共用 avtag 这一位；列表常驻只出 avtag=1，
	// 否则删掉的账号还会留在列表里（审计实测：删除后 total 仍为 10）。
	db.Where("`sys_user`.avtag = 1")

	var phonenumber = sysUser.Phonenumber
	if phonenumber != "" {
		db.Where("`sys_user`.monum = ? ", phonenumber)
	}
	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		db.Where("`sys_user`.crtim >= ?", startTime1)
		db.Where("`sys_user`.crtim <= ?", endTime1)
	}

	if err := db.Count(&total).Error; err != nil {
		return tools.Fail()
	}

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

func SelectUserParmList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysUser := params.Other.(SysUser)

	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysUserExcel

	var db = tenant.DB(ctx).Model(&rows).
		Select("`sys_user`.*, d.name as dept_name, d.label as leader").
		Joins("left join sys_org d on d.id = `sys_user`.orgid")

	var userId = sysUser.UserId
	if userId != "" {
		db.Where("`sys_user`.id = ?", userId)
	}
	var deptId = sysUser.DeptId
	if deptId != "" {
		db.Where("`sys_user`.orgid = ? OR `sys_user`.orgid IN (SELECT t.id FROM sys_org t WHERE find_in_set(?, t.tier))", deptId, deptId)
	}

	var userName = sysUser.UserName
	if userName != "" {
		db.Where("`sys_user`.username like concat('%', ?, '%')", userName)
	}

	// WHY: DeleteUserById 把行写成 avtag=0（dump 没有单独的 del_flag 列），
	// 所以「已删除」和「已停用」在这张表里共用 avtag 这一位；列表常驻只出 avtag=1，
	// 否则删掉的账号还会留在列表里（审计实测：删除后 total 仍为 10）。
	db.Where("`sys_user`.avtag = 1")

	var phonenumber = sysUser.Phonenumber
	if phonenumber != "" {
		db.Where("`sys_user`.monum = ? ", phonenumber)
	}
	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		db.Where("`sys_user`.crtim >= ?", startTime1)
		db.Where("`sys_user`.crtim <= ?", endTime1)
	}

	if err := db.Count(&total).Error; err != nil {
		return tools.Fail()
	}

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

func GetUserDeptTree(ctx context.Context) []SysDeptDto {

	var param = tools.SearchTableDataParam{
		Other: SysDept{},
	}

	var result, total = GetDeptList(ctx, param, false)
	var data []SysDeptDto
	for i := 0; i < int(total); i++ {
		var bean = result[i]
		if bean.ParentId == "" {
			dept := SysDeptDto{
				Id:    bean.DeptId,
				Label: bean.DeptName,
			}
			data = append(data, getDeptChildren(result, dept))
		}
	}

	return data
}

func getDeptChildren(list []SysDeptResult, dept SysDeptDto) SysDeptDto {
	var data []SysDeptDto
	for i := 0; i < len(list); i++ {
		var bean = list[i]
		if bean.ParentId == dept.Id {
			dept := SysDeptDto{
				Id:    bean.DeptId,
				Label: bean.DeptName,
			}
			data = append(data, getDeptChildren(list, dept))
		}
	}
	dept.Children = data
	return dept
}

func ImportUserData(ctx context.Context, tid string, users []SysUserParm, updateSupport string) (string, string) {
	var errList []string
	var error string
	for i := 0; i < len(users); i++ {
		var u1 = users[i]
		u1.CreateTime = time.Now()
		var userName = u1.UserName
		u2, err := FindUserByName(ctx, tid, userName)
		if err != nil {
			errList = append(errList, strconv.Itoa(i+1)+"："+userName+"（"+err.Error()+"）")
			continue
		}

		password := SelectConfigByKey(ctx, "sys.user.initPassword")
		var pwd = ""
		if password != "" {
			pwd, _ = utils2.PasswordHash(password)
		} else {
			pwd, _ = utils2.PasswordHash("123456")
		}

		u1.Password = pwd
		var d = strconv.Itoa(i + 1)
		if u2.UserId == "" {
			err := SaveUser(ctx, u1)
			if err != "" {
				error = "error"
				errList = append(errList, d+"、用户名："+userName+"，添加失败<br/>")
			} else {
				errList = append(errList, d+"、用户名："+userName+"，添加成功<br/>")
			}
		} else {
			if updateSupport == "true" {
				userIds := make([]string, 0)
				userIds = append(userIds, u2.UserId)
				DeleteUser(ctx, userIds)
				err := SaveUser(ctx, u1)
				if err != "" {
					error = "error"
					errList = append(errList, d+"、用户名："+userName+"，添加失败<br/>")
				} else {
					errList = append(errList, d+"、用户名："+userName+"，添加成功<br/>")
				}
			} else {
				error = "error"
				errList = append(errList, d+"、用户名："+userName+"，已存在<br/>")
			}
		}
	}
	var result string
	for _, i := range errList {
		result += i
	}
	return error, result
}

func SaveUser(ctx context.Context, user SysUserParm) string {
	var result = ""
	var u = SysUser{
		UserId:      newUserId(), // WHY: sys_user.id 是 varchar(36)，前端表单不带主键，必须后端生成
		NickName:    user.NickName,
		DeptId:      user.DeptId,
		UserName:    user.UserName,
		UserType:    "00",
		Email:       user.Email,
		Phonenumber: user.Phonenumber,
		Sex:         user.Sex,
		Avatar:      user.Avatar,
		Password:    user.Password,
		LoginDate:   user.CreateTime,
		Status:      true,
		DelFlag:     "0",
		CreateBy:    user.CreateBy,
		CreateTime:  user.CreateTime,
		UpdateTime:  user.CreateTime,
		Remark:      user.Remark,
	}
	// 用户行、sys_actor、角色关联、岗位关联在一个事务里：任何一步失败整体回滚。
	// WHY 改掉 defer+recover 回删补偿（TXN001）：补偿本身也可能失败（库挂了照样回删不掉），
	// 而且「先提交再回删」的窗口里，别的事务能读到那行半成品。原子性该由事务给。
	err := tenant.DB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&SysUser{}).Create(&u).Error; err != nil {
			return err
		}
		user.UserId = u.UserId
		if err := addRolesByUser(tx, user); err != nil {
			return err
		}
		return addPostsByUser(tx, user)
	})
	if err != nil {
		return "" + err.Error()
	}
	return result
}

func UploadUser(ctx context.Context, userParm SysUserParm) {
	var userIds = []string{userParm.UserId}
	DeleteRolesByUser(ctx, userIds)
	AddRolesByUser(ctx, userParm)
	DeletePostByUser(ctx, userIds)
	AddPostByUser(ctx, userParm)
	var user = SysUser{
		UserId:      userParm.UserId,
		DeptId:      userParm.DeptId,
		NickName:    userParm.NickName,
		Phonenumber: userParm.Phonenumber,
		Email:       userParm.Email,
		Sex:         userParm.Sex,
		Status:      boolx.Bool(userParm.Status == "0"),
		Remark:      userParm.Remark,
	}
	err := tenant.DB(ctx).Updates(&user).Error
	if err != nil {
		panic(R.ReturnFailMsg("更新信息失败"))
	}
}

func EditProfileUserInfo(ctx context.Context, userId string, param Userparam) R.Result {
	var user SysUser
	err1 := tenant.DB(ctx).Where("id = ?", userId).First(&user)

	if err1.Error != nil {
		return R.ReturnFailMsg("未找到用户")
	}

	data := make(map[string]interface{})

	if param.NickName != "" {
		data["nick_name"] = param.NickName
	}

	if param.Email != "" {
		data["email"] = param.Email
	}

	if param.Phonenumber != "" {
		data["phonenumber"] = param.Phonenumber
	}

	if param.Sex != "" {
		data["sex"] = param.Sex
	}
	//等价于: UPDATE `foods` SET `price` = '35', `stock` = '0'  WHERE (user_id = '2')
	err2 := tenant.DB(ctx).Model(&SysUser{}).Where("id = ?", userId).Updates(data)

	if err2.Error != nil {
		return R.ReturnFailMsg("修改失败")
	}

	return R.ReturnSuccess("修改成功")
}

func DeleteUser(ctx context.Context, userId []string) R.Result {
	for _, v := range userId {
		// 本租户的超管不可删：判据来自 ctl_tenant.owner_id，不是某个硬编码的 id
		if IsTenantOwner(ctx, v) {
			return R.ReturnFailMsg("管理员数据不开操作")
		}
	}
	// 删除部门管理
	DeletePostByUser(ctx, userId)
	// 删除角色管理
	DeleteRolesByUser(ctx, userId)
	// 删除用户
	DeleteUserById(ctx, userId)
	return R.ReturnSuccess("操作成功")
}

func DeleteUserById(ctx context.Context, userId []string) R.Result {
	err := tenant.DB(ctx).Exec("update sys_user set avtag = 0 where id in (?) ", userId).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func ChangeUserStatus(ctx context.Context, param SysUserParm) R.Result {
	data := make(map[string]interface{})

	if param.Status != "" {
		avtag := 0
		if param.Status == "0" {
			avtag = 1
		}
		data["avtag"] = avtag // WHY: 列名是 avtag；RuoYi 的 0=正常 对应 avtag 1
	}

	//等价于: UPDATE `foods` SET `price` = '35', `stock` = '0'  WHERE (user_id = '2')
	err2 := tenant.DB(ctx).Model(&SysUser{}).Where("id = ?", param.UserId).Updates(data)
	if err2.Error != nil {
		return R.ReturnFailMsg("修改失败")
	}

	return R.ReturnSuccess("修改成功")
}

func ResetPwd(ctx context.Context, param SysUserParm) R.Result {
	data := make(map[string]interface{})

	if param.Password != "" {
		var pwd, _ = utils2.PasswordHash(param.Password)
		data["password"] = pwd
	}

	//等价于: UPDATE `foods` SET `price` = '35', `stock` = '0'  WHERE (user_id = '2')
	err2 := tenant.DB(ctx).Model(&SysUser{}).Where("id = ?", param.UserId).Updates(data)
	if err2.Error != nil {
		return R.ReturnFailMsg("修改失败")
	}

	return R.ReturnSuccess("修改成功")
}

// newUserId 造一个 varchar(36) 用户主键。
// WHY: dump 的 sys_user.id 是 varchar(36)（u1/u2…），新增接口的表单没有主键字段，
// 不自增就会插进空串（浏览器新增用户实测：id=” 直接违反主键约定）。
func newUserId() string {
	return "u" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
