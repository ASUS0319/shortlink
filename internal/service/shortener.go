package service

import (
	"awesomeProject/internal/base62"
	"awesomeProject/internal/cache" //缓存
	"awesomeProject/internal/store" //存储
	"sync/atomic"                   //做自增计数器
)

type Shortener struct {
	store store.Store
	cache *cache.Cache
	seq   atomic.Int64
}

func New(st store.Store, c *cache.Cache) *Shortener {
	return &Shortener{store: st, cache: c}
}

// shorten创建短链，同一个网址返回已有短码（幂等）
func (s *Shortener) Shorten(url string) (string, error) {
	//幂等检查
	if code, ok := s.store.Exists(url); ok {
		return code, nil
	}
	//分配id加编码
	id := s.seq.Add(1) //自增
	code, _ := base62.Encode(id)
	//先持久化，再写缓存，避免脏数据
	if err := s.store.Save(code, url); err != nil {
		return "", err
	}
	s.cache.Set(code, []string{url})
	return code, nil
}

// Resolve查询短码对应长网址，先查缓存再查存储
// 查缓存-未命中查库-回填
func (s *Shortener) Resolve(code string) ([]string, error) {
	//命中缓存
	if url, ok := s.cache.Get(code); ok {
		return url, nil
	}
	//缓存未命中查库
	url, err := s.store.Get(code)
	if err != nil {
		return nil, err
	}
	//回填
	s.cache.Set(code, []string{url})
	return []string{url}, nil
}
