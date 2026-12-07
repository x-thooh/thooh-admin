package system

import (
	"github.com/x-thooh/thooh-admin/app/admin/model/cache"
	"github.com/x-thooh/thooh-admin/app/admin/model/system"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func ListDict(context *gin.Context) {
	pageNum, _ := strconv.Atoi(context.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(context.DefaultQuery("pageSize", "10"))

	dictType := context.DefaultQuery("dictType", "")
	status := context.DefaultQuery("status", "")
	dictLabel := context.DefaultQuery("dictLabel", "")

	beginTime := context.DefaultQuery("params[beginTime]", "")
	endTime := context.DefaultQuery("params[endTime]", "")

	var param = tools.SearchTableDataParam{
		PageNum:  pageNum,
		PageSize: pageSize,
		Other: system.SysDictData{
			DictType:  dictType,
			Status:    bitx.Str(status),
			DictLabel: dictLabel,
		},
		Params: tools.Params{
			BeginTime: beginTime,
			EndTime:   endTime,
		},
	}
	result := system.SelectDictDataList(context.Request.Context(), param, false)
	context.JSON(http.StatusOK, gin.H{
		"msg":   "操作成功",
		"code":  http.StatusOK,
		"rows":  result.Rows,
		"total": result.Total,
	})
}

func ExportDict(context *gin.Context) {
	pageNum, _ := strconv.Atoi(context.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(context.DefaultQuery("pageSize", "10"))

	beginTime := context.DefaultQuery("params[beginTime]", "")
	endTime := context.DefaultQuery("params[endTime]", "")

	var param = tools.SearchTableDataParam{
		PageNum:  pageNum,
		PageSize: pageSize,
		Other:    system.SysDictData{},
		Params: tools.Params{
			BeginTime: beginTime,
			EndTime:   endTime,
		},
	}
	result := system.SelectDictDataList(context.Request.Context(), param, false)
	var list = result.Rows.([]system.SysDictData)
	//定义首行标题
	dataKey := make([]map[string]string, 0)
	dataKey = append(dataKey, map[string]string{
		"key":    "dictCode",
		"title":  "字典编码",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictSort",
		"title":  "字典排序",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictLabel",
		"title":  "字典标签",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictValue",
		"title":  "字典键值",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictType",
		"title":  "字典类型",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "isDefault",
		"title":  "是否默认",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "status",
		"title":  "状态",
		"width":  "10",
		"is_num": "0",
	})
	//填充数据
	data := make([]map[string]interface{}, 0)
	if len(list) > 0 {
		for _, v := range list {
			defaults := v.IsDefault
			var df = ""
			if "Y" == defaults {
				df = "是"
			}
			if "N" == defaults {
				df = "否"
			}
			var status = v.Status
			statusStr := ""
			if status == "0" {
				statusStr = "正常"
			}
			if status == "1" {
				statusStr = "停用"
			}
			data = append(data, map[string]interface{}{
				"dictCode":  v.DictCode,
				"dictSort":  v.DictSort,
				"dictLabel": v.DictLabel,
				"dictValue": v.DictValue,
				"dictType":  v.DictType,
				"isDefault": df,
				"status":    statusStr,
			})
		}
	}
	ex := tools.NewMyExcel()
	ex.ExportToWeb(dataKey, data, context.Writer)
}

func GetDictCode(context *gin.Context) {
	dictCode := context.Param("dictCode")
	result := system.FindDictCodeById(context.Request.Context(), dictCode)
	context.JSON(http.StatusOK, gin.H{
		"msg":  "操作成功",
		"code": http.StatusOK,
		"data": result,
	})
}

func GetDictDataByDictType(context *gin.Context) {
	dictType := context.Param("dictType")
	result := cache.GetDictDataCacheByType(dictType)
	if result == nil {
		result = system.SelectDictDataByType(context.Request.Context(), dictType)
	}
	if result == nil {
		// WHY: nil 切片会被序列化成 JSON null，前端的字典转换器 (app.js 的 responseConverter)
		// 会执行 e.content instanceof Array 而抛 "Cannot read properties of null"（浏览器实测）。
		result = []system.SysDictData{}
	}
	context.JSON(http.StatusOK, gin.H{
		"msg":  "操作成功",
		"code": http.StatusOK,
		"data": result,
	})
}

func SaveDictData(context *gin.Context) {
	userId, _ := context.Get("userId")
	var dictDataParam system.SysDictData
	if err := context.ShouldBind(&dictDataParam); err != nil {
		context.JSON(http.StatusOK, R.ReturnFailMsg("参数不能为空"))
		return
	}
	user := system.FindUserById(context.Request.Context(), userId)
	dictDataParam.CreateBy = user.UserName
	dictDataParam.CreateTime = time.Now()
	dictDataParam.UpdateTime = time.Now()
	result := system.SaveDictData(context.Request.Context(), dictDataParam)
	cache.RefreshDictDataCache(context.Request.Context(), dictDataParam.DictType)
	context.JSON(http.StatusOK, result)
}

func UpdateDictData(context *gin.Context) {
	userId, _ := context.Get("userId")
	var dictDataParam system.SysDictData
	if err := context.ShouldBind(&dictDataParam); err != nil {
		context.JSON(http.StatusOK, R.ReturnFailMsg("参数不能为空"))
		return
	}
	user := system.FindUserById(context.Request.Context(), userId)
	dictDataParam.UpdateBy = user.UserName
	dictDataParam.UpdateTime = time.Now()
	result := system.EditDictData(context.Request.Context(), dictDataParam)
	cache.RefreshDictDataCache(context.Request.Context(), dictDataParam.DictType)
	context.JSON(http.StatusOK, result)
}

func DeleteDictData(context *gin.Context) {
	var dictCodes = context.Param("dictCodes")
	var dictTypes []string
	for _, dictCode := range utils.SplitStr(dictCodes) {
		oneRow := system.FindDictCodeById(context.Request.Context(), dictCode)
		dictTypes = append(dictTypes, oneRow.DictType)
	}
	result := system.DeleteDictData(context.Request.Context(), dictCodes)
	//刷新缓存
	for _, dictType := range dictTypes {
		cache.RefreshDictDataCache(context.Request.Context(), dictType)
	}
	context.JSON(http.StatusOK, result)
}

// ListDictType 分页接口
func ListDictType(context *gin.Context) {
	pageNum, _ := strconv.Atoi(context.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(context.DefaultQuery("pageSize", "10"))

	dictName := context.DefaultQuery("dictName", "")
	dictType := context.DefaultQuery("dictType", "")
	status := context.DefaultQuery("status", "")

	beginTime := context.DefaultQuery("params[beginTime]", "")
	endTime := context.DefaultQuery("params[endTime]", "")

	var param = tools.SearchTableDataParam{
		PageNum:  pageNum,
		PageSize: pageSize,
		Other: system.SysDictType{
			DictName: dictName,
			DictType: dictType,
			Status:   bitx.Str(status),
		},
		Params: tools.Params{
			BeginTime: beginTime,
			EndTime:   endTime,
		},
	}
	var result = system.SelectSysDictTypeList(context.Request.Context(), param, true)
	context.JSON(http.StatusOK, result)
}

func ExportType(context *gin.Context) {

	pageNum, _ := strconv.Atoi(context.DefaultQuery("pageNum", "1"))
	pageSize, _ := strconv.Atoi(context.DefaultQuery("pageSize", "10"))

	dictName := context.DefaultQuery("dictName", "")
	dictType := context.DefaultQuery("dictType", "")
	status := context.DefaultQuery("status", "")

	beginTime := context.DefaultQuery("params[beginTime]", "")
	endTime := context.DefaultQuery("params[endTime]", "")

	var param = tools.SearchTableDataParam{
		PageNum:  pageNum,
		PageSize: pageSize,
		Other: system.SysDictType{
			DictName: dictName,
			DictType: dictType,
			Status:   bitx.Str(status),
		},
		Params: tools.Params{
			BeginTime: beginTime,
			EndTime:   endTime,
		},
	}
	var result = system.SelectSysDictTypeList(context.Request.Context(), param, false)

	var list = result.Rows.([]system.SysDictType)
	//定义首行标题
	dataKey := make([]map[string]string, 0)
	dataKey = append(dataKey, map[string]string{
		"key":    "dictId",
		"title":  "字典主键",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictName",
		"title":  "字典名称",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "dictType",
		"title":  "字典类型",
		"width":  "10",
		"is_num": "0",
	})
	dataKey = append(dataKey, map[string]string{
		"key":    "status",
		"title":  "状态",
		"width":  "10",
		"is_num": "0",
	})
	//填充数据
	data := make([]map[string]interface{}, 0)
	if len(list) > 0 {
		for _, v := range list {
			status = string(v.Status)
			var statusStr = ""
			if status == "0" {
				statusStr = "正常"
			}
			if status == "1" {
				statusStr = "停用"
			}
			data = append(data, map[string]interface{}{
				"dictId":   v.DictId,
				"dictName": v.DictName,
				"dictType": v.DictType,
				"status":   statusStr,
			})
		}
	}
	ex := tools.NewMyExcel()
	ex.ExportToWeb(dataKey, data, context.Writer)
}

func GetTypeDict(context *gin.Context) {
	dictId := context.Param("dictId")
	result := system.FindTypeDictById(context.Request.Context(), dictId)
	context.JSON(http.StatusOK, gin.H{
		"msg":  "操作成功",
		"code": http.StatusOK,
		"data": result,
	})
}

func SaveType(context *gin.Context) {
	var dictTypeParam system.SysDictType
	if err := context.ShouldBind(&dictTypeParam); err != nil {
		context.JSON(http.StatusOK, R.ReturnFailMsg("参数不能为空"))
		return
	}
	result := system.SaveType(context.Request.Context(), dictTypeParam)
	cache.RefreshDictDataCache(context.Request.Context(), dictTypeParam.DictType)
	context.JSON(http.StatusOK, result)
}

func UpdateType(context *gin.Context) {
	var dictTypeParam system.SysDictType
	if err := context.ShouldBind(&dictTypeParam); err != nil {
		context.JSON(http.StatusOK, R.ReturnFailMsg("参数不能为空"))
		return
	}
	result := system.UpdateType(context.Request.Context(), dictTypeParam)
	cache.RefreshDictDataCache(context.Request.Context(), dictTypeParam.DictType)
	context.JSON(http.StatusOK, result)
}

func DeleteDataType(context *gin.Context) {
	dictIds := context.Param("dictIds")
	var dictTypes []string
	for _, dictId := range utils.SplitStr(dictIds) {
		dictById := system.FindTypeDictById(context.Request.Context(), dictId)
		dictTypes = append(dictTypes, dictById.DictType)
	}
	result := system.DeleteDataType(context.Request.Context(), dictIds)
	for _, dictType := range dictTypes {
		cache.DeleteDictDataCache(dictType)
	}
	context.JSON(http.StatusOK, result)
}

func RefreshCache(context *gin.Context) {
	/*删除缓存*/
	err := cache.DeleteAllDictCache()
	if err != nil {
		R.FailErr(context, err)
		return
	}
	/*重新赋值初始化参数*/
	cache.InitDictCache(context.Request.Context())
	context.JSON(http.StatusOK, R.ReturnSuccess("操作成功"))
}

func GetOptionSelect(context *gin.Context) {
	result := system.GetOptionSelect(context.Request.Context())
	context.JSON(http.StatusOK, result)
}
