package application

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestService_ListPrefectures(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	tx := testdb.Begin(t, db)

	name := "県" + testdb.Unique(t)
	id := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})

	got, err := NewService(tx).ListPrefectures(t.Context())
	if err != nil {
		t.Fatalf("ListPrefectures() error = %v, want nil", err)
	}

	// 全件を返すため、他のテストの行も見える。自分の行が含まれることで確かめる
	want := PrefectureItem{ID: id, Name: name}
	for _, item := range got {
		if item == want {
			return
		}
	}
	t.Errorf("ListPrefectures() = %+v, want %+v を含む", got, want)
}

func TestService_ListPrefectures_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).ListPrefectures(t.Context())
	if !errors.Is(err, want) {
		t.Errorf("ListPrefectures() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}
