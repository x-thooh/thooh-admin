package cache

import (
	"github.com/x-thooh/thooh-admin/app/admin/model/constants"
	"github.com/x-thooh/thooh-admin/common/config"
	"github.com/x-thooh/thooh-admin/pkg/cache/redisCache"
	"strconv"
	"time"
)

// pwdErrKey 是密码错误计数的键。
//
// 租户必须在键里：原来只有 username，于是 A 租户连错 5 次会把 B 租户的同名用户
// 一起锁掉——跨租户的 DoS，不是性能问题。分隔符用 ":"，与键前缀自身的结尾一致。
func pwdErrKey(tid, username string) string {
	return constants.PwdErrCntCacheKey + tid + ":" + username
}

// GetPasswordTryCount	获取输入次数
func GetPasswordTryCount(tid, username string) int {
	countStr, err := redisCache.NewRedisCache().Get(pwdErrKey(tid, username))
	if err != nil || len(countStr) <= 0 {
		return 0
	}
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return 0
	}
	return count
}

// SetPasswordTryCount 次数+1
func SetPasswordTryCount(tid, username string, count int) {
	redisCache.NewRedisCache().Put(pwdErrKey(tid, username), strconv.Itoa(count), time.Duration(config.UserPassword.LockTime)*time.Minute)
}

// DeletePasswordTryCount 删除
func DeletePasswordTryCount(tid, username string) {
	redisCache.NewRedisCache().Del(pwdErrKey(tid, username))
}
