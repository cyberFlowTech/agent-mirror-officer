package openclaw

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)

// CurrentUnix 抽成函数，便于后续测试替换。
func CurrentUnix() int64 {
	return time.Now().Unix()
}

// BuildPlaceholderSign 当前返回占位签名，仅用于骨架阶段保证调用链完整。
//
// TODO:
// 需要替换成与 zapry-authen/CheckAuth 一致的真实签名算法。
func BuildPlaceholderSign(userID int64, sessID string, signTime int64) string {
	sum := md5.Sum([]byte(fmt.Sprintf("%d|%s|%d", userID, sessID, signTime)))
	return hex.EncodeToString(sum[:])
}

