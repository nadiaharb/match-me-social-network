package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/lib/pq"
)

var DB *sql.DB

func InitDb(logger *log.Logger, mainDb *sql.DB, dataSourceName string) error {
	// Check if the user 'matchertest' exists in the PostgreSQL cluster
	var userExists bool
	err := mainDb.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_user WHERE usename = 'matchertest')").Scan(&userExists)
	if err != nil {
		return fmt.Errorf("error checking if user 'matchertest' exists: %v", err)
	}

	// If user 'matchertest' doesn't exist, create the user
	if !userExists {
		_, err := mainDb.Exec("CREATE USER matchertest WITH PASSWORD '123'")
		if err != nil {
			return fmt.Errorf("failed to create user 'matchertest': %v", err)
		}
		logger.Println("User 'matchertest' created successfully")

		// Grant CREATEDB privilege to user 'matchertest'
		_, err = mainDb.Exec("ALTER USER matchertest CREATEDB")
		if err != nil {
			return fmt.Errorf("failed to grant CREATEDB privilege to user 'matchertest': %v", err)
		}
		logger.Println("CREATEDB privilege granted to user 'matchertest'")
	} else {
		logger.Println("User 'matchertest' already exists")
	}
	// Connect to the default database (postgres) to create 'mydb'
	_, err = mainDb.Exec("CREATE DATABASE mydb")
	if err != nil {
		logger.Printf("Failed to create database 'mydb': %v", err)
		// Check if the error is related to database already exists
		if isDatabaseExistsError(err) {
			logger.Println("Database 'mydb' already exists")
		} else {
			return fmt.Errorf("failed to create database 'mydb': %v", err)
		}
	} else {
		logger.Println("Database 'mydb' created successfully")
	}

	// Close the connection to the default database (postgres)
	err = mainDb.Close()
	if err != nil {
		return fmt.Errorf("error closing database connection: %v", err)
	}

	// Connect to 'mydb' as superuser  to grant privileges
	dbMydb, err := sql.Open("postgres", dataSourceName+"mydb?sslmode=disable")
	if err != nil {
		return fmt.Errorf("failed to connect to 'mydb': %v", err)
	}
	defer dbMydb.Close()

	// Grant all privileges on 'mydb' to the user 'matchertest'
	_, err = dbMydb.Exec("GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO matchertest")
	if err != nil {
		return fmt.Errorf("failed to grant privileges on 'mydb' to user 'matchertest': %v", err)
	}
	logger.Println("Privileges granted to user 'matchertest' on 'mydb'")
	// Connect to 'mydb' as 'matchertest' for subsequent operations
	DB, err = sql.Open("postgres", "postgres://matchertest:123@localhost:5432/mydb?sslmode=disable")
	if err != nil {
		return fmt.Errorf("failed to connect to 'mydb' as user 'matchertest': %v", err)
	}
	//defer DB.Close()
	//logger.Print(DB)
	return nil
}

// grantPrivileges is never used?
// grantPrivileges grants all privileges on all tables, sequences, and functions in public schema to the specified user
func grantPrivileges(db *sql.DB, username string) error {
	_, err := db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO %s", username))
	if err != nil {
		return fmt.Errorf("error granting privileges on tables: %v", err)
	}

	_, err = db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO %s", username))
	if err != nil {
		return fmt.Errorf("error granting privileges on sequences: %v", err)
	}

	_, err = db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO %s", username))
	if err != nil {
		return fmt.Errorf("error granting privileges on functions: %v", err)
	}

	return nil
}

func isDatabaseExistsError(err error) bool {
	if err, ok := err.(*pq.Error); ok {
		return err.Code.Name() == "duplicate_database"
	}
	return false
}
