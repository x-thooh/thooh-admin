package groupc

import (
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/r"
	"github.com/x-thooh/thooh-admin/common/utils"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func Get(c *gin.Context) {
	pageNum, _ := strconv.Atoi(c.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var list []SysGroupCate
	// 1. 构建基础查询
	queryDB := tenant.DB(c.Request.Context()).Model(&SysGroupCate{})
	//if name != "" {
	//	queryDB = queryDB.Where("name LIKE ?", "%"+name+"%")
	//}
	// 可以继续链式添加其他条件，如 .Where("status = ?", "active")

	// 2. 封装分页请求参数
	pagination := &r.PaginationQuery{
		Page:     pageNum,
		PageSize: pageSize,
	}

	// 3. 调用通用分页函数
	paginate, err := r.Paginate(queryDB, &list, pagination)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, r.Ok(paginate))
}

func GetTree(c *gin.Context) {
	var sql = "select id,name,pid from sys_group_cate"
	var list []r.Ltree
	err := tenant.DB(c.Request.Context()).Raw(sql).Scan(&list).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	tree := r.BuildLtree(list)
	c.JSON(http.StatusOK, r.Ok(tree))
}

func GetInfo(c *gin.Context) {
	id := c.Param("id")
	var main SysGroupCate
	tenant.DB(c.Request.Context()).First(&main, "id = ?", id)
	if main.Id == "" {
		c.JSON(http.StatusOK, R.ReturnFailMsg("未找到记录"))
		return
	}
	c.JSON(http.StatusOK, r.Ok(main))
}

func Post(c *gin.Context) {
	var main SysGroupCate
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
		return
	}
	main.Id = utils.NextIdStr()
	err := tenant.DB(c.Request.Context()).Create(&main).Error
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(main.Id))

}

func Put(c *gin.Context) {
	var main SysGroupCate
	if err := c.ShouldBindBodyWith(&main, binding.JSON); err != nil {
		R.FailParam(c, err)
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
		err := tenant.DB(c.Request.Context()).Where("id = ?", arr[i]).Delete(&SysGroupCate{}).Error
		if err != nil {
			R.FailErr(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, r.Ok(len(arr)))
}
