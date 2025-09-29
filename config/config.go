package config

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	var err error
	connStr := os.Getenv("DATABASE_URL") // Railway pakai env DATABASE_URL
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to DB: ", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("DB unreachable: ", err)
	}
	log.Println("Database connected ✅")
}
