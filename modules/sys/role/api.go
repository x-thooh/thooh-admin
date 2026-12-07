package role

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/common/r"
	"github.com/x-thooh/thooh-admin/common/utils"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func Get(c *gin.Context) {
	pageNum, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var list []SysRole
	queryDB := tenant.DB(c.Request.Context()).Model(&SysRole{})
	pagination := &r.PaginationQuery{
		Page:     pageNum,
		PageSize: pageSize,
	}
	paginate, err := r.Paginate(queryDB, &list, pagination)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, r.Ok(paginate))
}

func GetInfo(c *gin.Context) {
	id := c.Param("id")
	var main SysRole
	tenant.DB(c.Request.Context()).Preload("Users").First(&main, "id = ?", id)
	if main.Id == 0 {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}

	//成员、菜单与接口
	var actorSql = "select t.id,t.name from sys_actor t inner join sys_role_actor a on a.aid=t.id where a.rid=?"
	err := tenant.DB(c.Request.Context()).Raw(actorSql, main.Id).Scan(&main.Actors).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	err = tenant.DB(c.Request.Context()).Raw("select mid id from sys_role_menu where tenant_id = ? and rid=?", tenant.Current(c.Request.Context()), main.Id).Scan(&main.Menus).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	err = tenant.DB(c.Request.Context()).Raw("select aid id from sys_role_api where tenant_id = ? and rid=?", tenant.Current(c.Request.Context()), main.Id).Scan(&main.Apis).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main SysRole
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Id = utils.NextId()
	main.Crtim = timex.Time(time.Now())
	main.Uptim = main.Crtim
	err := tenant.DB(c.Request.Context()).Create(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	if err := insertMapping(c.Request.Context(), main); err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))
}

func insertMapping(ctx context.Context, main SysRole) error {
	actors := make([]SysRoleActor, len(main.Actors))

	for i, src := range main.Actors {
		actors[i] = SysRoleActor{
			Rid: main.Id,
			Aid: src.Id,
		}
	}
	result := tenant.DB(ctx).CreateInBatches(actors, 10)

	if result.Error != nil {
		return result.Error
	}

	menus := make([]SysRoleMenu, len(main.Menus))

	for i, src := range main.Menus {
		menus[i] = SysRoleMenu{
			Rid: main.Id,
			Mid: src,
		}
	}
	result = tenant.DB(ctx).CreateInBatches(menus, 10)

	if result.Error != nil {
		return result.Error
	}

	apis := make([]SysRoleApi, len(main.Apis))

	for i, src := range main.Apis {
		apis[i] = SysRoleApi{
			Rid: main.Id,
			Aid: src,
		}
	}
	result = tenant.DB(ctx).CreateInBatches(apis, 10)

	if result.Error != nil {
		return result.Error
	}
	return nil
}

func Put(c *gin.Context) {
	var main SysRole
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Uptim = timex.Time(time.Now())
	tenant.DB(c.Request.Context()).Exec("delete from sys_role_actor where rid = ?", main.Id)
	tenant.DB(c.Request.Context()).Exec("delete from sys_role_menu where rid = ?", main.Id)
	tenant.DB(c.Request.Context()).Exec("delete from sys_role_api where rid = ?", main.Id)
	if err := insertMapping(c.Request.Context(), main); err != nil {
		R.FailErr(c, err)
		return
	}
	err := tenant.DB(c.Request.Context()).Select("*").Omit("crtim,cruid").Updates(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))

}

func Delete(c *gin.Context) {
	var ids = c.Param("ids")
	arr := strings.Split(ids, ",")
	for i := 0; i < len(arr); i++ {
		err := tenant.DB(c.Request.Context()).Where("id = ?", arr[i]).Delete(&SysRole{}).Error
		if err != nil {
			R.FailErr(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, r.Ok(len(arr)))
}

func GetPerms(c *gin.Context) {
	var menuSql = "select id,name,pid,icon,type from sys_menu where avtag=1 order by ornum"
	var menus []MenuVo
	err := tenant.DB(c.Request.Context()).Raw(menuSql).Scan(&menus).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}

	var apiSql = "select id,name,menid from sys_api where avtag=1 order by ornum"
	var apis []ApiVo
	err = tenant.DB(c.Request.Context()).Raw(apiSql).Scan(&apis).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}

	for i := range menus {
		for j := range apis {
			if apis[j].Menid == menus[i].Id {
				menus[i].Apis = append(menus[i].Apis, apis[j])
			}
		}
	}
	c.JSON(http.StatusOK, r.Ok(menus))
}
