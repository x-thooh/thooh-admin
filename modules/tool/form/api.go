package form

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/common/r"
	"github.com/x-thooh/thooh-admin/common/utils"
	"github.com/x-thooh/thooh-admin/pkg/cache"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func Get(c *gin.Context) {
	pageNum, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var list []ToolForm
	queryDB := tenant.DB(c.Request.Context()).Model(&ToolForm{})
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
	var main ToolForm
	tenant.DB(c.Request.Context()).First(&main, "id = ?", id)
	if main.Id == 0 {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main ToolForm
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Id = utils.NextId()
	main.Crtim = timex.Time(time.Now())
	main.Uptim = main.Crtim
	main.Name = time.Now().Format("2006-01-02 15:04:05")
	err := tenant.DB(c.Request.Context()).Create(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	// 元数据变了，UI 契约的缓存就必须失效：不清的话前端会拿到旧的列与字段，
	// 而且它会一直拿到过期的那份，直到 TTL 到期——那是最难查的一类「改了没生效」
	cache.InvalidateUISchema(tenant.Current(c.Request.Context()), main.Name)
	c.JSON(http.StatusOK, r.Ok(main.Id))

}

func Put(c *gin.Context) {
	var main ToolForm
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
	cache.InvalidateUISchema(tenant.Current(c.Request.Context()), main.Name)
	c.JSON(http.StatusOK, r.Ok(main.Id))
}

func Delete(c *gin.Context) {
	var ids = c.Param("ids")
	arr := strings.Split(ids, ",")
	for i := 0; i < len(arr); i++ {
		// 先取 name：删掉之后就不知道要失效哪一份契约了
		var name string
		_ = tenant.DB(c.Request.Context()).Raw("select name from tool_form where id = ?", arr[i]).Scan(&name).Error
		err := tenant.DB(c.Request.Context()).Where("id = ?", arr[i]).Delete(&ToolForm{}).Error
		if err != nil {
			R.FailErr(c, err)
			return
		}
		if name != "" {
			cache.InvalidateUISchema(tenant.Current(c.Request.Context()), name)
		}
	}
	c.JSON(http.StatusOK, r.Ok(len(arr)))
}
