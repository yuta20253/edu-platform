package infrastructure_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestFindAllPrefectures(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	tx := testdb.Begin(t, db)

	want := map[uint]string{}
	for _, name := range []string{"北海道", "沖縄県"} {
		name += testdb.Unique(t)
		want[testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})] = name
	}

	got, err := infrastructure.FindAllPrefectures(t.Context(), tx)
	if err != nil {
		t.Fatalf("FindAllPrefectures() error = %v, want nil", err)
	}

	// 他のテストの行も見えるため、自分が作った行が含まれることで確かめる
	found := map[uint]string{}
	for _, p := range got {
		if _, ok := want[p.ID]; ok {
			found[p.ID] = p.Name
		}
	}
	for id, name := range want {
		if found[id] != name {
			t.Errorf("FindAllPrefectures()にid=%d name=%qが含まれません（got name=%q）", id, name, found[id])
		}
	}
}
