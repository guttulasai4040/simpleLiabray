package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// DB is the global database connection
var DB *sql.DB

// ConnectDB initializes the PostgreSQL connection
func ConnectDB() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found. Using environment variables instead")
	}



	// Read credentials from environment variables
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")

	// Default values if env variables are missing
	if user == "" {
		user = "postgres"
	}
	if password == "" {
		password = "newpassword"
	}
	if dbname == "" {
		dbname = "library"
	}
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}

	// Debug print to ensure correct credentials
	fmt.Println("Connecting to PostgreSQL with:", user, password, dbname, host, port)

	// PostgreSQL connection string
	connStr := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=disable",
		user, password, dbname, host, port,
	)

	// Open connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Test connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Connected to PostgreSQL database successfully!")
	DB = db
}
