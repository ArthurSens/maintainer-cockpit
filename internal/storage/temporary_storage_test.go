package storage

import (
	"database/sql"
	"testing"
)

// Run this test inside the runtime image as well: small fixtures do not force
// SQLite to spill temporary pages to disk and miss an absent /tmp directory.
func TestSQLiteDiskBackedTemporaryStorage(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		PRAGMA temp_store = FILE;
		PRAGMA temp.cache_size = 1;
		CREATE TEMP TABLE spill (payload BLOB);
		WITH RECURSIVE rows(n) AS (
			SELECT 1 UNION ALL SELECT n + 1 FROM rows WHERE n < 512
		)
		INSERT INTO spill SELECT zeroblob(4096) FROM rows;
	`)
	if err != nil {
		t.Fatalf("write disk-backed SQLite temporary pages: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM spill").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 512 {
		t.Fatalf("temporary rows = %d, want 512", count)
	}
}
