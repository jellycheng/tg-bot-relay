package tz

import (
	"sync"
	"time"

	// 内嵌 IANA 时区数据，避免 Alpine/无 zoneinfo 环境下 LoadLocation 失败。
	_ "time/tzdata"
)

const LocationName = "Asia/Shanghai"

var (
	initOnce sync.Once
	initErr  error
	loc      *time.Location
)

// Init 将 time.Local 设为 Asia/Shanghai，应在进程启动早期调用。
func Init() error {
	initOnce.Do(func() {
		loc, initErr = time.LoadLocation(LocationName)
		if initErr != nil {
			return
		}
		time.Local = loc
	})
	return initErr
}

// Location 返回 Asia/Shanghai；若尚未 Init 成功会再尝试加载。
func Location() *time.Location {
	if loc != nil {
		return loc
	}
	if l, err := time.LoadLocation(LocationName); err == nil {
		return l
	}
	return time.FixedZone("CST", 8*3600)
}