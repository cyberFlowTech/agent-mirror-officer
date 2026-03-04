package sqlite

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

// DB 封装 SQLite 连接，WAL 模式与旧库兼容。
type DB struct {
	Path string
	conn *sql.DB
	mu   sync.Mutex
}

var errDBNotInitialized = errors.New("sqlite db not initialized")

// DefaultDBPath 默认数据库路径（与 Python data/elena.db 对齐）。
func DefaultDBPath() string {
	dir := filepath.Join(".", "data")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "elena.db")
}

// Open 打开或创建数据库并应用 PRAGMA，不建表。
func (db *DB) Open(path string) error {
	if path == "" {
		path = DefaultDBPath()
	}
	db.Path = path
	_ = os.MkdirAll(filepath.Dir(path), 0755)

	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	db.conn = conn

	// 与 Python db 一致
	for _, q := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA cache_size=-8000",
		"PRAGMA temp_store=MEMORY",
		"PRAGMA mmap_size=67108864",
	} {
		if _, err := conn.Exec(q); err != nil {
			_ = conn.Close()
			return err
		}
	}
	log.Printf("[SQLite] 连接已建立 | 路径: %s", path)
	return nil
}

// Close 关闭连接。
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.conn == nil {
		return nil
	}
	err := db.conn.Close()
	db.conn = nil
	log.Println("[SQLite] 连接已关闭")
	return err
}

// Conn 返回当前连接（供 DAO 使用）。调用方不得关闭。
func (db *DB) Conn() *sql.DB {
	return db.conn
}

func (db *DB) ensureConn() error {
	if db == nil || db.conn == nil {
		return errDBNotInitialized
	}
	return nil
}

// InitTables 执行建表 SQL，幂等。
func (db *DB) InitTables() error {
	if err := db.ensureConn(); err != nil {
		return err
	}
	_, err := db.conn.Exec(CreateTablesSQL)
	if err != nil {
		return err
	}
	log.Println("[SQLite] 表初始化完成")
	return nil
}

// Exec 执行写操作（内部带锁，简单串行化）。
func (db *DB) Exec(query string, args ...interface{}) (sql.Result, error) {
	if err := db.ensureConn(); err != nil {
		return nil, err
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.conn.Exec(query, args...)
}

// QueryRow 查询单行。
func (db *DB) QueryRow(query string, args ...interface{}) *sql.Row {
	return db.conn.QueryRow(query, args...)
}

// Query 查询多行。
func (db *DB) Query(query string, args ...interface{}) (*sql.Rows, error) {
	if err := db.ensureConn(); err != nil {
		return nil, err
	}
	return db.conn.Query(query, args...)
}

// WithTx 在同一个事务中执行 fn，适合需要原子读写的场景。
func (db *DB) WithTx(fn func(tx *sql.Tx) error) error {
	if err := db.ensureConn(); err != nil {
		return err
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Default 全局默认 DB 实例，由 InitDefault 初始化。
var Default *DB

// InitDefault 使用配置中的路径（空则用默认）打开数据库并建表。
func InitDefault(databasePath string) error {
	Default = &DB{}
	if err := Default.Open(databasePath); err != nil {
		return err
	}
	return Default.InitTables()
}
