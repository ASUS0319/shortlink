package store

import (
	"database/sql"

	"awesomeProject/internal/base62"
)

type MySQLStore struct {
	db *sql.DB
}

// 依赖注入
func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}
func (s *MySQLStore) Save(code, url string) error {
	_, err := s.db.Exec("INSERT INTO `url` (code, url) VALUES(?, ?)", code, url)
	return err
}
func (s *MySQLStore) Get(code string) (string, error) {
	var url string
	err := s.db.QueryRow("SELECT url FROM `url` WHERE code=?", code).Scan(&url)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return url, err
}
func (s *MySQLStore) Exists(url string) (string, bool) {
	var code string
	err := s.db.QueryRow("SELECT code FROM `url` WHERE url=?", url).Scan(&code)
	if err != nil {
		return "", false // 没查到，或查询出错
	}
	return code, true // 查到 → 存在
}

// MaxID 返回已有短码中最大的编号(解码 base62 得到),用于启动时恢复发号器。
func (s *MySQLStore) MaxID() (int64, error) {
	rows, err := s.db.Query("SELECT code FROM `url`")
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var max int64
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return 0, err
		}
		if id, err := base62.Decode(code); err == nil && id > max {
			max = id
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	return max, nil
}
