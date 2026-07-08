package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func Connect() {
	host := env("DBHOST", "localhost")
	port := env("DBPORT", "5432")
	user := env("DBUSERNAME", "postgres")
	pass := env("DBPASS", "")
	name := env("DBNAME", "postgres")
	sslmode := env("DBSSLMODE", "disable")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, pass, name, sslmode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("DB open error:", err)
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(10 * time.Minute)

	if err = db.Ping(); err != nil {
		log.Fatal("DB ping error:", err)
	}

	DB = db
	log.Println("PostgreSQL Connected")
}