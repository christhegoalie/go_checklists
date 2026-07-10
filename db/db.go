package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

type DB struct {
	config Config
	conn   *sql.DB
}
type Config struct {
	Database string
}

func NewDB(config Config) *DB {
	d, err := sql.Open("sqlite", config.Database)
	if err != nil {
		log.Fatal("Open connection failed:", err)
	}

	if err := d.Ping(); err != nil {
		log.Fatal("Ping failed:", err)
	}

	// SQLite doesn't benefit from lots of concurrent connections.
	d.SetMaxOpenConns(5)
	d.SetMaxIdleConns(1)

	return &DB{
		config: config,
		conn:   d,
	}
}

func (d *DB) Close() {
	d.conn.Close()
}

func (d *DB) QueryRow(query string, args ...any) *sql.Row {
	return d.conn.QueryRow(query, args...)
}

func (d *DB) Query(query string, args ...any) (*sql.Rows, error) {
	return d.conn.Query(query, args...)
}

func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.conn.Exec(query, args...)
}

func (d *DB) Begin() (*sql.Tx, error) {
	return d.conn.Begin()
}

func SampleConfig() Config {
	return Config{
		Database: "local.db",
	}
}
func Sample() *DB {
	d := NewDB(SampleConfig())
	d.CreateDatabase()
	return d
}
