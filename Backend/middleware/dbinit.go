package middleware

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

// InitDB handles t5he environment variables and establishes the database connection handshake
func InitDB() *DBConn {
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "mydb"
	}
	dbPass := os.Getenv("DB_PASSWORD")
	if dbPass == "" {
		dbPass = "secret"
	}

	var dsn string = fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbName, dbPass)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return (&DBConn{DB: nil, Err: err})
	}

	// Verifica che la connessione sia effettivamente attiva
	if err = db.Ping(); err != nil {
		return (&DBConn{DB: nil, Err: err})
	}

	log.Println("Successfully connected to the database!")
	return (&DBConn{DB: db, Err: nil})
}
