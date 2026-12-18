package store

import (
	"errors"
)

// 表示短码不存在
var ErrNotFound = errors.New("short link not found")

type Store interface {
	Save(code, url string) error     //保存短码及网址映射
	Get(code string) (string, error) //根基短码查网址

	Exists(url string) (string, bool) //根据网址查是否生成过短码

	MaxID() (int64, error) //已有短码中的最大编号,启动时用来恢复发号器
}
