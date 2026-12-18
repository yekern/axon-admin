package demo

import (
	"testing"

	"github.com/yekern/axon/testutil"
)

func TestClearDatabasePreservesMigrationTables(t *testing.T) {
	db := testutil.TestDB(t)
	stmts := []string{
		"CREATE TABLE goose_db_version (id INTEGER PRIMARY KEY, version_id INTEGER NOT NULL)",
		"CREATE TABLE goose_lock (id INTEGER PRIMARY KEY)",
		"CREATE TABLE sample_parent (id INTEGER PRIMARY KEY, name TEXT)",
		"CREATE TABLE sample_child (id INTEGER PRIMARY KEY, parent_id INTEGER REFERENCES sample_parent(id))",
		"INSERT INTO goose_db_version (id, version_id) VALUES (1, 42)",
		"INSERT INTO sample_parent (id, name) VALUES (1, 'p1'), (2, 'p2')",
		"INSERT INTO sample_child (id, parent_id) VALUES (1, 1), (2, 2)",
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatalf("setup %q: %v", stmt, err)
		}
	}
	if err := clearDatabase(db); err != nil {
		t.Fatalf("clearDatabase: %v", err)
	}
	var goose, parent, child int64
	if err := db.Table("goose_db_version").Count(&goose).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("sample_parent").Count(&parent).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("sample_child").Count(&child).Error; err != nil {
		t.Fatal(err)
	}
	if goose != 1 {
		t.Fatalf("migration table rows=%d want 1", goose)
	}
	if parent != 0 || child != 0 {
		t.Fatalf("business rows parent=%d child=%d want 0/0", parent, child)
	}
}

func TestPreservedTableAndQuote(t *testing.T) {
	for _, name := range []string{"goose_db_version", "goose_lock", "sqlite_sequence", "schema_migrations"} {
		if !isPreservedTable(name) {
			t.Fatalf("%s should be preserved", name)
		}
	}
	for _, name := range []string{"admin_user", "sys_config", "sample_parent"} {
		if isPreservedTable(name) {
			t.Fatalf("%s should be cleared", name)
		}
	}
	if got := quoteIdentifier("mysql", "admin_user"); got != "`admin_user`" {
		t.Fatalf("mysql quote=%q", got)
	}
	if got := quoteIdentifier("postgres", "admin_user"); got != `"admin_user"` {
		t.Fatalf("postgres quote=%q", got)
	}
}
