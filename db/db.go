package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "embed"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaSQL string

const currentSchemaVersion = 1

// NewDB returns go-sqlite3 driver based *sql.DB.
func NewDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	
	// Auto-migrate schema
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		// Create tables if database file is new
		if _, err := db.Exec(schemaSQL); err != nil {
			return nil, fmt.Errorf("failed to create tables: %w", err)
		}
	} else {
		// Check existing schema version
		var version int
		row := db.QueryRow("PRAGMA user_version")
		if err := row.Scan(&version); err != nil {
			return nil, fmt.Errorf("failed to check schema version: %w", err)
		}
		
		// Run migrations if needed
		if version < currentSchemaVersion {
			// Execute migration logic here
		}
	}
	
	_, err = db.Exec(`PRAGMA foreign_keys = ON;`)
	if err != nil {
		return nil, err
	}
	return db, nil
}
