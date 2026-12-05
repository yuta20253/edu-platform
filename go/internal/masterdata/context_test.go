package masterdata_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// masterFixture は、高校・学年・住所を1件ずつ持つテストデータの識別子です。
type masterFixture struct {
	pref, school, grade, address uint
	city                         string
}

func setupMasters(t *testing.T, tx *gorm.DB) masterFixture {
	t.Helper()

	u := testdb.Unique(t)
	f := masterFixture{city: "市" + u}
	f.pref = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	f.school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": f.pref, "name": "高校" + u, "school_code": "S" + u,
	})
	f.grade = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": f.school, "year": 5,
	})
	f.address = testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": f.pref, "postal_code": "060-0001", "city": f.city, "town": "町",
	})

	return f
}

// delegationCase は、同じ操作を Context と Service で呼ぶ組です。
type delegationCase struct {
	name string
	call func() (any, error)
	want func() (any, error)
}

func delegationCases(
	ctx context.Context,
	c *masterdata.Context,
	svc *application.Service,
	f masterFixture,
) []delegationCase {
	return []delegationCase{
		{
			name: "FindHighSchools",
			call: func() (any, error) { return c.FindHighSchools(ctx, []uint{f.school}) },
			want: func() (any, error) { return svc.FindHighSchools(ctx, []uint{f.school}) },
		},
		{
			name: "FindGrades",
			call: func() (any, error) { return c.FindGrades(ctx, []uint{f.grade}) },
			want: func() (any, error) { return svc.FindGrades(ctx, []uint{f.grade}) },
		},
		{
			name: "FindGradesByHighSchoolID",
			call: func() (any, error) { return c.FindGradesByHighSchoolID(ctx, f.school) },
			want: func() (any, error) { return svc.FindGradesByHighSchoolID(ctx, f.school) },
		},
		{
			name: "FindGradeIDsByYear",
			call: func() (any, error) { return c.FindGradeIDsByYear(ctx, 5) },
			want: func() (any, error) { return svc.FindGradeIDsByYear(ctx, 5) },
		},
		{
			name: "FindAddresses",
			call: func() (any, error) { return c.FindAddresses(ctx, []uint{f.address}) },
			want: func() (any, error) { return svc.FindAddresses(ctx, []uint{f.address}) },
		},
		{
			name: "SearchAddressCandidates",
			call: func() (any, error) { return c.SearchAddressCandidates(ctx, f.pref, f.city, "") },
			want: func() (any, error) { return svc.SearchAddressCandidates(ctx, f.pref, f.city, "") },
		},
	}
}

func TestContext_DelegatesToService(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupMasters(t, tx)

	c := masterdata.NewContext(tx, discardLogger())
	tests := delegationCases(t.Context(), c, application.NewService(tx), f)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.call()
			if err != nil {
				t.Fatalf("Context.%s() error = %v, want nil", tt.name, err)
			}
			want, err := tt.want()
			if err != nil {
				t.Fatalf("Service.%s() error = %v, want nil", tt.name, err)
			}
			if reflect.ValueOf(got).Len() == 0 {
				t.Fatalf("Context.%s() = %#v, want 作成した行を含む結果", tt.name, got)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Context.%s() = %#v, want %#v", tt.name, got, want)
			}
		})
	}
}

// mustObserve は、6つの公開操作それぞれの結果に f の行が含まれるかを返します。
func mustObserve(
	ctx context.Context,
	t *testing.T,
	c *masterdata.Context,
	f masterFixture,
) map[string]bool {
	t.Helper()

	seen := map[string]bool{}
	check := func(name string, found bool, err error) {
		if err != nil {
			t.Fatalf("%s() error = %v, want nil", name, err)
		}
		seen[name] = found
	}

	schools, err := c.FindHighSchools(ctx, []uint{f.school})
	check("FindHighSchools", len(schools) == 1 && schools[0].ID == f.school, err)
	grades, err := c.FindGrades(ctx, []uint{f.grade})
	check("FindGrades", len(grades) == 1 && grades[0].ID == f.grade, err)
	grades, err = c.FindGradesByHighSchoolID(ctx, f.school)
	check("FindGradesByHighSchoolID", len(grades) == 1 && grades[0].ID == f.grade, err)
	gradeIDs, err := c.FindGradeIDsByYear(ctx, 5)
	check("FindGradeIDsByYear", slices.Contains(gradeIDs, f.grade), err)
	addresses, err := c.FindAddresses(ctx, []uint{f.address})
	check("FindAddresses", len(addresses) == 1 && addresses[0].ID == f.address, err)
	candidates, err := c.SearchAddressCandidates(ctx, f.pref, f.city, "")
	check("SearchAddressCandidates", len(candidates) == 1 && candidates[0].ID == f.address, err)

	return seen
}

// runAndRollback は、RunInTx で開始したトランザクションの中で f の行を作り、inTx を呼んでからロールバックします。
func runAndRollback(
	t *testing.T,
	db *gorm.DB,
	inTx func(ctx context.Context, f masterFixture),
) masterFixture {
	t.Helper()

	// fn から返してトランザクションをロールバックさせるためのエラー
	errRollback := errors.New("rollback")

	var f masterFixture
	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		f = setupMasters(t, tx)
		inTx(ctx, f)

		return errRollback // 行を残さないよう、常にロールバックする
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errRollback)
	}

	return f
}

func TestContext_UsesCallerTransaction(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	// Context にはトランザクションではなく通常の接続を渡す。ctx からトランザクションを引き継ぐことを確かめる
	c := masterdata.NewContext(db, discardLogger())

	runAndRollback(t, db, func(ctx context.Context, f masterFixture) {
		for name, found := range mustObserve(ctx, t, c, f) {
			if !found {
				t.Errorf("%s()の結果にトランザクション内で作成した未コミットの行が含まれません", name)
			}
		}
	})
}

func TestContext_RolledBackRowsAreNotVisible(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	c := masterdata.NewContext(db, discardLogger())

	f := runAndRollback(t, db, func(context.Context, masterFixture) {})

	for name, found := range mustObserve(t.Context(), t, c, f) {
		if found {
			t.Errorf("%s()の結果にロールバックした行が含まれます", name)
		}
	}
}
