package menu

import (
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
	var list []SysMenu
	queryDB := tenant.DB(c.Request.Context()).Model(&SysMenu{})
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

func GetList(c *gin.Context) {
	var sql = "select * from sys_menu"
	var list []SysMenu
	err := tenant.DB(c.Request.Context()).Raw(sql).Scan(&list).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(list))
}

func GetTree(c *gin.Context) {
	var sql = "select id,name,pid from sys_menu"
	var list []r.Stree
	err := tenant.DB(c.Request.Context()).Raw(sql).Scan(&list).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	tree := r.TreeBuild(list)
	c.JSON(http.StatusOK, r.Ok(tree))
}

func GetInfo(c *gin.Context) {
	id := c.Param("id")
	var main SysMenu
	tenant.DB(c.Request.Context()).First(&main, "id = ?", id)
	if main.Id == 0 {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main SysMenu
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
	c.JSON(http.StatusOK, r.Ok(main.Id))

}

func Put(c *gin.Context) {
	var main SysMenu
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Uptim = timex.Time(time.Now())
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
		err := tenant.DB(c.Request.Context()).Where("id = ?", arr[i]).Delete(&SysMenu{}).Error
		if err != nil {
			R.FailErr(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, r.Ok(len(arr)))
}
