package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func initDatabase() error {
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgres"
	}
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "postgres-db"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "product_db"
	}

	// Connect to postgres database to create the target database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres sslmode=disable", dbHost, dbUser, dbPassword)

	maxRetries := 30
	retryCount := 0

	for retryCount < maxRetries {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			retryCount++
			log.Printf("Waiting for database... (%d/%d)", retryCount, maxRetries)
			time.Sleep(1 * time.Second)
			continue
		}

		if err := db.Ping(); err != nil {
			db.Close()
			retryCount++
			log.Printf("Waiting for database... (%d/%d)", retryCount, maxRetries)
			time.Sleep(1 * time.Second)
			continue
		}

		// Check if database exists
		var exists bool
		err = db.QueryRow("SELECT 1 FROM pg_database WHERE datname = $1", dbName).Scan(&exists)
		if err != nil && err != sql.ErrNoRows {
			db.Close()
			return fmt.Errorf("error checking database: %v", err)
		}

		if !exists {
			// Create database
			_, err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
			if err != nil {
				db.Close()
				return fmt.Errorf("error creating database: %v", err)
			}
			log.Printf("Database %s created successfully", dbName)
		} else {
			log.Printf("Database %s already exists", dbName)
		}

		db.Close()
		return nil
	}

	return fmt.Errorf("failed to connect to database after maximum retries")
}

func main() {
	if err := initDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
}

