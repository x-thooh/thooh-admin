package monitor

import (
	"context"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"time"

	"github.com/jinzhu/copier"
	"github.com/x-thooh/thooh-admin/app/admin/model/system"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
)

type SysJobParam struct {
	JobId          int
	Concurrent     string
	CronExpression string
	InvokeTarget   string
	JobGroup       string
	JobName        string
	MisfirePolicy  string
	Status         string
}
type SysJob struct {
	JobId          int       `json:"jobId" gorm:"column:id;primaryKey"` //表示主键
	JobName        string    `json:"jobName" gorm:"column:name"`
	JobGroup       string    `json:"jobGroup" gorm:"-"` // dump 无此列
	InvokeTarget   string    `json:"invokeTarget" gorm:"column:code"`
	CronExpression string    `json:"cronExpression" gorm:"column:cron"`
	MisfirePolicy  int       `json:"misfirePolicy" gorm:"column:retyp"`
	Concurrent     int       `json:"concurrent" gorm:"column:concurrent"` // T-69 补的列：原来没有列，字段恒为 0
	Status         bitx.Str  `json:"status" gorm:"column:avtag"`
	CreateBy       string    `json:"createBy" gorm:"-"` // dump 无此列
	CreateTime     time.Time `json:"createTime" gorm:"column:crtim;type:datetime"`
	UpdateBy       string    `json:"updateBy" gorm:"-"`   // dump 无此列
	UpdateTime     time.Time `json:"updateTime" gorm:"-"` // dump 无此列
	Remark         string    `json:"remark" gorm:"column:notes"`
}

// TableName 指定数据库表名称
func (SysJob) TableName() string {
	return "mon_job"
}

type SysJobLog struct {
	TenantId      string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	JobLogId      int       `json:"jobLogId" gorm:"column:id;primaryKey"`             //表示主键
	JobName       string    `json:"jobName" gorm:"column:name"`
	JobGroup      string    `json:"jobGroup" gorm:"-"`     // dump 无此列
	InvokeTarget  string    `json:"invokeTarget" gorm:"-"` // dump 无此列
	JobMessage    string    `json:"jobMessage" gorm:"column:msg"`
	ExceptionInfo string    `json:"exceptionInfo" gorm:"-"` // dump 无此列
	StartTime     string    `json:"startTime" gorm:"column:sttim"`
	StopTime      string    `json:"stopTime" gorm:"column:entim"`
	Status        string    `json:"status" gorm:"column:ret"`
	CreateTime    time.Time `json:"createTime" gorm:"-"` // dump 无此列
}

// TableName 指定数据库表名称
func (SysJobLog) TableName() string {
	return "mon_job_log"
}

func SelectJobList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) ([]SysJob, int64) {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysJob := params.Other.(SysJob)

	var jobName = sysJob.JobName
	var jobGroup = sysJob.JobGroup
	var status = sysJob.Status
	var invokeTarget = sysJob.InvokeTarget

	var total int64
	db := tenant.DB(ctx).Model(SysJob{})

	if jobName != "" {
		db.Where("name like ?", "%"+jobName+"%")
	}
	if jobGroup != "" {
		// dump 无 job_group 列，忽略该条件
		_ = jobGroup
	}
	if status != "" {
		db.Where("status = ?", status)
	}
	if invokeTarget != "" {
		db.Where("code like concat('%', ?, '%')", invokeTarget)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0
	}

	var list []SysJob
	if isPage {
		offset := (pageNum - 1) * pageSize
		db.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list)
	} else {
		db.Order("id DESC").Find(&list)
	}
	return list, total
}

func FindJobById(ctx context.Context, jobId string) SysJob {
	var job SysJob
	err := tenant.DB(ctx).Where("id = ?", jobId).First(&job).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return job
}

func SaveJob(ctx context.Context, jobParam SysJobParam, userId interface{}) R.Result {
	var job SysJob
	err := copier.Copy(&job, jobParam)
	job.CreateTime = time.Now()
	user := system.FindUserById(ctx, userId)
	job.CreateBy = user.UserName
	if job.JobId == 0 {
		job.JobId = int(utils2.NextIntId())
	}
	err = tenant.DB(ctx).Model(&SysJob{}).Create(&job).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func UploadJob(ctx context.Context, jobParam SysJob, userId interface{}) R.Result {
	var job SysJob
	err := copier.Copy(&job, jobParam)
	user := system.FindUserById(ctx, userId)
	job.UpdateBy = user.UserName
	job.UpdateTime = time.Now()
	if jobParam.JobId == 0 {
		jobParam.JobId = int(utils2.NextIntId())
	}
	err = tenant.DB(ctx).Model(&SysJob{}).Create(&jobParam).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess("操作成功")
}

func SelectJobLogList(ctx context.Context, params tools.SearchTableDataParam) ([]SysJobLog, int64) {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysJobLog := params.Other.(SysJobLog)
	var jobName = sysJobLog.JobName
	var jobGroup = sysJobLog.JobGroup
	var status = sysJobLog.Status

	var total int64
	db := tenant.DB(ctx).Model(SysJobLog{})

	if jobName != "" {
		db.Where("name like ?", "%"+jobName+"%")
	}
	if jobGroup != "" {
		// dump 无 job_group 列，忽略该条件
		_ = jobGroup
	}

	if status != "" {
		db.Where("status = ?", status)
	}
	// mon_job_log 无创建时间列，忽略 beginTime/endTime 条件

	if err := db.Count(&total).Error; err != nil {
		return nil, 0
	}
	offset := (pageNum - 1) * pageSize
	var list []SysJobLog
	db.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list)
	return list, total
}

func FindJobLogById(ctx context.Context, id string) R.Result {
	var jobLog SysJobLog
	err := tenant.DB(ctx).Where("id = ?", id).First(&jobLog).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess(jobLog)
}

func (param *SysJobLog) JobLogAdd(ctx context.Context) R.Result {
	param.CreateTime = time.Now()
	if param.JobLogId == 0 {
		param.JobLogId = int(utils2.NextIntId())
	}
	if err := tenant.DB(ctx).Model(&SysJobLog{}).Create(&param).Error; err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DetectJob(ctx context.Context, jobIds string) {
	if err := tenant.DB(ctx).Where("id in ( ? )", jobIds).Delete(&SysJob{}).Error; err != nil {
		panic(R.FailResult(err))
	}
}

func ChangeStatus(ctx context.Context, jobId string, status string) {
	err := tenant.DB(ctx).Model(&SysJob{}).Where("id", jobId).Updates("status=" + status).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}

func DetectJobLog(ctx context.Context, ids string) {
	err := tenant.DB(ctx).Where("id in ( ? )", utils2.Split(ids)).Delete(&SysJobLog{}).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}

func ClearJobLog(ctx context.Context) R.Result {
	if err := tenant.DB(ctx).Exec("truncate table mon_job_log").Error; err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}
