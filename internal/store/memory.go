package store

import (
	"sync"

	"awesomeProject/internal/base62"
)

type MemoryStore struct {
	mu sync.RWMutex //sync.RWMutex 读写锁，读可以并发，写独占，//保护两个map的一致性
	//两个map要同时更新
	byCode map[string]string //code -> URL 查 重定向
	byURL  map[string]string //URL -> code 查 幂等（是否重复）
}

func NewMemoryStore() *MemoryStore { //指针；1，方法要修改数据，指针接收者才能改到原对象
	// 2，锁不能被复制，按值传递会把锁也复制一份，导致两个锁保护同一个数据，
	//3，共享同一个实例
	return &MemoryStore{
		byCode: make(map[string]string), //初始化空map
		byURL:  make(map[string]string), //初始化空map
		// mu不必初始化，sync.RWMutex 的零值就是“未加锁”状态，直接可用
	}
}
func (s *MemoryStore) Save(code, url string) error {
	s.mu.Lock()         //互斥锁，只允许一个线程进入临界区
	defer s.mu.Unlock() //在return之后解锁
	s.byCode[code] = url
	s.byURL[url] = code
	return nil
}
func (s *MemoryStore) Get(code string) (string, error) { // 只读
	s.mu.RLock() //读写锁，读并发，写独占
	defer s.mu.RUnlock()
	url, ok := s.byCode[code]
	if !ok {
		return "", ErrNotFound
	}
	return url, nil
}
func (s *MemoryStore) Exists(url string) (string, bool) { //只读
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.byURL[url]
	return url, ok
}

// MaxID 返回已有短码中最大的编号(解码 base62 得到),用于启动时恢复发号器。
func (s *MemoryStore) MaxID() (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var max int64
	for code := range s.byCode {
		if id, err := base62.Decode(code); err == nil && id > max {
			max = id
		}
	}
	return max, nil
}
