package repository

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

const schema string = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL
, title VARCHAR NOT NULL, comment TEXT, repeat TEXT(128));

CREATE INDEX scheduler_date_IDX ON scheduler (date);
`

type Repository struct {
	db *sql.DB
}

// New открывает файл БД и при необходимости создаёт
func New(dbFile string, logger *log.Logger) (*Repository, error) {
	_, err := os.Stat(dbFile)

	// Запоминаем, существовал ли файл до подключения SQLite
	var install bool
	if err != nil && os.IsNotExist(err) {
		install = true
	}

	// Подключение к БД
	// Если файла не существовало, SQLite создаст при подключении
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed open database: %w", err)
	}

	// Отправляем пинг к БД
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed connect to database: %w", err)
	}

	// Если файл не существовал, создаем структуру базы
	if install {
		if _, err := db.Exec(schema); err != nil {
			return nil, fmt.Errorf("failed exec scheme: %w", err)
		}
		logger.Printf("The database file %q did not exist so it was created", dbFile)
	}

	return &Repository{db}, nil
}

func (r *Repository) Close() {
	if r.db != nil {
		r.db.Close()
	}
}
