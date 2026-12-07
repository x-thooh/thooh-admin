package system

import (
	"context"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"time"

	"gorm.io/gorm"
)

// SysPost model：数据库字段
type SysPost struct {
	TenantId   string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	PostId     string    `json:"postId" gorm:"column:id;primaryKey"`               //表示主键
	PostCode   string    `json:"postCode" gorm:"column:label"`
	PostName   string    `json:"postName" gorm:"column:name"`
	PostSort   int       `json:"postSort" gorm:"column:ornum"`
	Status     bitx.Str  `json:"status" gorm:"column:avtag"`
	CreateBy   string    `json:"createBy" gorm:"-"`
	CreateTime time.Time `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy   string    `json:"updateBy" gorm:"-"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark     string    `json:"remark" gorm:"column:notes"`
}

// TableName 指定数据库表名称
func (SysPost) TableName() string {
	return "sys_post"
}

func SelectUserPostGroup(ctx context.Context, userName string) string {
	var posts []SysPost
	var result = ""
	tenant.DB(ctx).Raw("select p.id as post_id, p.name as post_name, p.label as post_code "+
		"from sys_post p "+
		"left join sys_post_actor up on up.pid = p.id "+
		"left join sys_user u on u.id = up.aid "+
		"where u.username = ?", userName).Scan(&posts)
	if posts != nil {
		for i := range posts {
			sysPost := posts[i]
			if i == 0 {
				result = sysPost.PostName
			} else {
				result += "," + sysPost.PostName
			}
		}
	}
	return result
}

// 分页查询
func SelectSysPostList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {

	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysPost := params.Other.(SysPost)

	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysPost

	var db = tenant.DB(ctx).Model(&rows)

	var postCode = sysPost.PostCode
	if postCode != "" {
		db.Where("label like ?", "%"+postCode+"%")
	}
	var status = sysPost.Status
	if status != "" {
		db.Where("avtag = ?", status)
	}
	var postName = sysPost.PostName
	if postName != "" {
		db.Where("name like ?", "%"+postName+"%")
	}

	db.Order("ornum")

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

func SelectPostListByUserId(ctx context.Context, userId string) []string {
	var result []string
	tenant.DB(ctx).Raw("select p.id "+
		"from sys_post p "+
		"left join sys_post_actor up on up.pid = p.id "+
		"left join sys_user u on u.id = up.aid "+
		"where u.id = ? ", userId).Find(&result)
	return result
}

/*
*添加 岗位和用户关联
 */
func AddPostByUser(ctx context.Context, user SysUserParm) {
	if err := addPostsByUser(tenant.DB(ctx), user); err != nil {
		panic(R.FailResult(err))
	}
}

// addPostsByUser 是 tx 版本：事务由调用方给，错误靠返回值传（TXN001 的正面做法）。
func addPostsByUser(tx *gorm.DB, user SysUserParm) error {
	return addPostsByUserTx(tx, user.PostIds, user.UserId)
}

func AddPostListByUser(ctx context.Context, postIds []string, userId string) {
	if err := addPostsByUserTx(tenant.DB(ctx), postIds, userId); err != nil {
		panic(R.FailResult(err))
	}
}

func addPostsByUserTx(tx *gorm.DB, postIds []string, userId string) error {
	var posts []SysUserPost
	for i := 0; i < len(postIds); i++ {
		var post = SysUserPost{
			PostId: postIds[i],
			UserId: userId,
		}
		posts = append(posts, post)
	}
	if len(posts) == 0 {
		return nil // WHY: 没选岗位时 CreateInBatches(x, 0) 会失败（浏览器新增用户实测）
	}
	return tx.CreateInBatches(posts, len(posts)).Error
}

// 删除关联用户
func DeletePostByUser(ctx context.Context, userIds []string) {
	err := tenant.DB(ctx).Exec("delete from sys_post_actor where aid in (?) ", userIds).Error
	if err != nil {
		panic(R.ReturnFailMsg("删除部门关联用户失败"))
	}
}

func FindPostInfoById(ctx context.Context, postId string) SysPost {
	var post SysPost
	err := tenant.DB(ctx).Where("id = ?", postId).First(&post).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return post
}

func SavePost(ctx context.Context, post SysPost) R.Result {
	if post.PostId == "" {
		post.PostId = utils.NextStrId("p")
	}
	err := tenant.DB(ctx).Model(&SysPost{}).Create(&post).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func EditPost(ctx context.Context, sysPost SysPost) R.Result {
	err := tenant.DB(ctx).Updates(&sysPost).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DeletePost(ctx context.Context, postIds string) R.Result {
	err := tenant.DB(ctx).Where("id in (?)", utils.Split(postIds)).Delete(&SysPost{}).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}
