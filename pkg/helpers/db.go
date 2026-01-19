package helpers

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect() (*sql.DB, error) {
	// TODO: изменить инициализацию соединения с базой данных так, чтобы значения брались из dotenv файла.
	db, err := sql.Open("pgx", "host=localhost port=5432 user=services password=1234 dbname=services")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Close(db *sql.DB) {
	db.Close()
	if err := db.Close(); err != nil {
		panic(err)
	}
}
