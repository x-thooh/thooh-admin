package post

import (
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/common/r"
	"github.com/x-thooh/thooh-admin/common/utils"
	"github.com/x-thooh/thooh-admin/modules/sys/actor"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func Get(c *gin.Context) {
	pageNum, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var list []SysPost
	queryDB := tenant.DB(c.Request.Context()).Model(&SysPost{})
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
	var main SysPost
	tenant.DB(c.Request.Context()).Preload("Users").First(&main, "id = ?", id)
	if main.Id == "" {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main SysPost
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Id = utils.NextIdStr()
	main.Crtim = timex.Time(time.Now())
	main.Uptim = main.Crtim
	err := tenant.DB(c.Request.Context()).Create(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	var sysActor actor.SysActor
	sysActor.Id = main.Id
	sysActor.Name = main.Name
	sysActor.Type = 4
	err = tenant.DB(c.Request.Context()).Create(&sysActor).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))
}

func Put(c *gin.Context) {
	var main SysPost
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Uptim = timex.Time(time.Now())
	tenant.DB(c.Request.Context()).Exec("delete from sys_post_actor where pid = ?", main.Id)
	err := tenant.DB(c.Request.Context()).Select("*").Omit("crtim,cruid").Updates(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	tenant.DB(c.Request.Context()).Model(&actor.SysActor{}).Where("id = ?", main.Id).Update("name", main.Name)
	c.JSON(http.StatusOK, r.Ok(main.Id))

}

func Delete(c *gin.Context) {
	var ids = c.Param("ids")
	arr := strings.Split(ids, ",")
	for i := 0; i < len(arr); i++ {
		err := tenant.DB(c.Request.Context()).Where("id = ?", arr[i]).Delete(&SysPost{}).Error
		if err != nil {
			R.FailErr(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, r.Ok(len(arr)))
}
