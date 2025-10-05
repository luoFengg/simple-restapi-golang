package app

import (
	"belajar-restapi-golang/helper"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)
func NewDB() *sql.DB {
	connString := "host=localhost port=5432 user=postgres password=postgres dbname=belajar_golang sslmode=disable"
	db, err := sql.Open("postgres", connString)
	helper.PanicIfError(err)

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(60 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)
	return db
}