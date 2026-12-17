package store

import "database/sql"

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
