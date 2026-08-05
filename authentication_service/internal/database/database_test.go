package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewSQLiteDB(t *testing.T) {
	t.Run("in-memory database", func(t *testing.T) {
		db, err := NewSQLiteDB(":memory:")
		if err != nil {
			t.Fatalf("Failed to create in-memory database: %v", err)
		}
		defer db.Close()

		if db.DB == nil {
			t.Error("Expected database connection, got nil")
		}

		tables := []string{"users", "sessions", "email_verifications", "password_resets"}
		for _, table := range tables {
			var count int
			err := db.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
			if err != nil {
				t.Errorf("Failed to check table %s: %v", table, err)
			}
			if count == 0 {
				t.Errorf("Table %s was not created", table)
			}
		}
	})

	t.Run("file-based database", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "test.db")

		db, err := NewSQLiteDB(dbPath)
		if err != nil {
			t.Fatalf("Failed to create file-based database: %v", err)
		}
		defer db.Close()

		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			t.Error("Database file was not created")
		}
	})

	t.Run("foreign keys enabled", func(t *testing.T) {
		db, err := NewSQLiteDB(":memory:")
		if err != nil {
			t.Fatalf("Failed to create database: %v", err)
		}
		defer db.Close()

		var foreignKeys int
		err = db.DB.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys)
		if err != nil {
			t.Errorf("Failed to check foreign keys: %v", err)
		}
		if foreignKeys != 1 {
			t.Errorf("Expected foreign keys to be enabled (1), got %d", foreignKeys)
		}
	})

	t.Run("close database", func(t *testing.T) {
		db, err := NewSQLiteDB(":memory:")
		if err != nil {
			t.Fatalf("Failed to create database: %v", err)
		}

		err = db.Close()
		if err != nil {
			t.Errorf("Failed to close database: %v", err)
		}

		err = db.DB.Ping()
		if err == nil {
			t.Error("Expected error when pinging closed database, got nil")
		}
	})
}
