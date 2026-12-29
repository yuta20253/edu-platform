package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// taskUnits は、呼ばれた引数を記録して err を返す TaskUnitDirectory です。
type taskUnits struct {
	err                    error
	calls                  int
	taskID, unitID, userID uint
}

func (d *taskUnits) VerifyTaskUnit(_ context.Context, taskID, unitID, userID uint) error {
	d.calls++
	d.taskID, d.unitID, d.userID = taskID, unitID, userID

	return d.err
}

// showUnitDetail は、確認が err を返すサービスで、unitID の単元の詳細を取得します。
func showUnitDetail(
	t *testing.T, tx *gorm.DB, err error, unitID uint,
) (*application.StudentUnitDetail, error) {
	t.Helper()

	svc := application.NewShowUnitDetailService(tx, &taskUnits{err: err})

	return svc.ShowUnitDetail(t.Context(), 1, 2, unitID)
}

func TestShowUnitDetail(t *testing.T) {
	t.Run("正常系", testShowUnitDetail)
	t.Run("論理削除済み", testShowDeletedUnitDetail)
	t.Run("確認の引数", testShowUnitDetailVerifyArgs)
	t.Run("確認の失敗", testShowUnitDetailVerifyFailure)
	t.Run("不整合", testShowUnitDetailInconsistent)
	t.Run("検索の失敗", testShowUnitDetailQueryFailure)
}

// assertUnitDetail は、extra の列を持つコースと単元を用意して、取得できる内容を確かめます。
func assertUnitDetail(t *testing.T, extra ...map[string]any) {
	t.Helper()

	tx := setupTx(t)
	subject := insertSubject(t, tx, "教科"+testdb.Unique(t))
	course := insertCourse(t, tx, subject, append(extra,
		map[string]any{"level_number": 3, "level_name": "応用"})...)
	unit := insertUnit(t, tx, course, append(extra, map[string]any{"unit_name": "方程式"})...)

	got, err := showUnitDetail(t, tx, nil, unit)
	if err != nil {
		t.Fatalf("ShowUnitDetail() error = %v", err)
	}
	want := application.StudentUnitDetail{
		ID: unit, CourseID: course, UnitName: "方程式",
		Course: application.StudentUnitCourse{ID: course, LevelNumber: 3, LevelName: "応用"},
	}
	if *got != want {
		t.Errorf("ShowUnitDetail() = %+v, want %+v", *got, want)
	}
}

func testShowUnitDetail(t *testing.T) {
	assertUnitDetail(t)
}

func testShowDeletedUnitDetail(t *testing.T) {
	assertUnitDetail(t, deletedNow())
}

func testShowUnitDetailVerifyArgs(t *testing.T) {
	tx := setupTx(t)
	directory := &taskUnits{err: application.ErrTaskNotFound}
	svc := application.NewShowUnitDetailService(tx, directory)

	_, err := svc.ShowUnitDetail(t.Context(), 11, 22, 33)
	if !errors.Is(err, application.ErrTaskNotFound) {
		t.Fatalf("ShowUnitDetail() error = %v", err)
	}
	if directory.calls != 1 || directory.userID != 11 || directory.taskID != 22 ||
		directory.unitID != 33 {
		t.Errorf("VerifyTaskUnit の引数 = %+v, want 操作者11・タスク22・単元33", directory)
	}
}

func testShowUnitDetailVerifyFailure(t *testing.T) {
	for _, want := range []error{application.ErrTaskNotFound, application.ErrUnitNotFound} {
		tx := setupTx(t)
		unit := insertUnit(t, tx, insertCourse(t, tx, insertSubject(t, tx, "教科"+testdb.Unique(t))))
		queries := 0
		err := tx.Callback().Query().Before("gorm:query").
			Register("count_queries", func(*gorm.DB) { queries++ })
		if err != nil {
			t.Fatalf("コールバックの登録に失敗しました: %v", err)
		}

		got, err := showUnitDetail(t, tx, want, unit)
		if got != nil || !errors.Is(err, want) {
			t.Errorf("ShowUnitDetail() = %v, %v, want %v", got, err, want)
		}
		if queries != 0 {
			t.Errorf("単元の取得の回数 = %d, want 0", queries)
		}
	}
}

func testShowUnitDetailInconsistent(t *testing.T) {
	got, err := showUnitDetail(t, setupTx(t), nil, 0)
	if got != nil || !errors.Is(err, application.ErrUnitInconsistent) {
		t.Fatalf("ShowUnitDetail() = %v, %v, want %v", got, err, application.ErrUnitInconsistent)
	}
	// 調査できるように、対象の識別子を含める
	if !strings.Contains(err.Error(), "task_id=2 unit_id=0") {
		t.Errorf("error = %q, want task_id=2 unit_id=0 を含む", err)
	}
}

func testShowUnitDetailQueryFailure(t *testing.T) {
	db, want := mustClosedDB(t)

	got, err := showUnitDetail(t, db, nil, 1)
	if got != nil || !errors.Is(err, want) {
		t.Errorf("ShowUnitDetail() = %v, %v, want %v", got, err, want)
	}
}
