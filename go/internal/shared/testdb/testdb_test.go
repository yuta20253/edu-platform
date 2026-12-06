package testdb_test

import (
	"regexp"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestUnique_ReturnsDistinctDigits(t *testing.T) {
	digits := regexp.MustCompile(`^[0-9]+$`)
	seen := map[string]bool{}

	for range 1000 {
		got := testdb.Unique(t)
		if !digits.MatchString(got) || seen[got] {
			t.Fatalf("Unique() = %q, want unique digits (seen=%v)", got, seen[got])
		}

		seen[got] = true
	}
}

func TestCreateTables_IsIdempotentAndCreatesTables(t *testing.T) {
	db := testdb.Open(t)
	tables := []testdb.Table{
		testdb.Prefectures, testdb.HighSchools, testdb.Grades, testdb.Addresses,
		testdb.SchoolClasses, testdb.UserRoles, testdb.Users,
	}

	testdb.CreateTables(t, db, tables...)
	testdb.CreateTables(t, db, tables...)

	for _, table := range tables {
		var n int
		if err := db.Raw("SELECT COUNT(*) FROM information_schema.tables "+
			"WHERE table_schema = DATABASE() AND table_name = ?",
			table.Name).Scan(&n).Error; err != nil || n != 1 {
			t.Errorf("table %s: count = %d, err = %v, want 1", table.Name, n, err)
		}
	}
}

func TestBegin_RollsBackAtCleanup(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	name := "県" + testdb.Unique(t)

	t.Run("inner", func(t *testing.T) {
		tx := testdb.Begin(t, db)
		if err := tx.Exec("INSERT INTO prefectures (name, created_at, updated_at) "+
			"VALUES (?, NOW(6), NOW(6))", name).Error; err != nil {
			t.Fatalf("insert: %v", err)
		}
	})

	var n int64
	err := db.Raw("SELECT COUNT(*) FROM prefectures WHERE name = ?", name).Scan(&n).Error
	if err != nil || n != 0 {
		t.Errorf("rows after rollback = %d, err = %v, want 0", n, err)
	}
}
