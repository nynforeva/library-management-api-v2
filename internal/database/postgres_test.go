package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestPostgresConnection(t *testing.T) {
	if os.Getenv("PGDATABASE") == "" {
		t.Skip("PostgreSQL is not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var name string

	err = db.QueryRowContext(ctx, "SELECT current_database()").Scan(&name)
	if err != nil {
		t.Fatal(err)
	}

	if name != os.Getenv("PGDATABASE") {
		t.Fatalf("Unexpected database: %s", name)
	}

	t.Log("Connected to:", name)
}
