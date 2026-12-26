package application_test

import (
	"strconv"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// setupTx は、学習内容のテーブルを用意し、テストの終了時に巻き戻すトランザクションを返します。
func setupTx(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	createTables(t, db)

	return testdb.Begin(t, db)
}

func createTables(t *testing.T, db *gorm.DB) {
	t.Helper()

	testdb.CreateTables(t, db, testdb.Subjects, testdb.Courses, testdb.Units, testdb.Questions,
		testdb.QuestionChoices, testdb.QuestionHints, testdb.QuestionExplanations)
}

// mustClosedDB は、閉じた接続と、その接続へのクエリが返すエラーを返します。
func mustClosedDB(t *testing.T) (*gorm.DB, error) {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	var n int
	want := db.Raw("SELECT 1").Scan(&n).Error
	if want == nil {
		t.Fatal("閉じた接続へのクエリがエラーになりません")
	}

	return db, want
}

func deletedNow() map[string]any {
	return map[string]any{"deleted_at": time.Now().UTC()}
}

func insert(
	t *testing.T, tx *gorm.DB, table testdb.Table, values map[string]any,
	extra ...map[string]any,
) uint {
	t.Helper()

	for _, e := range extra {
		for k, v := range e {
			values[k] = v
		}
	}

	return testdb.Insert(t, tx, table, values)
}

func insertSubject(t *testing.T, tx *gorm.DB, name string) uint {
	t.Helper()

	return insert(t, tx, testdb.Subjects, map[string]any{"name": name})
}

func insertCourse(t *testing.T, tx *gorm.DB, subjectID uint, extra ...map[string]any) uint {
	t.Helper()

	values := map[string]any{"subject_id": subjectID, "level_name": "レベル" + testdb.Unique(t)}

	return insert(t, tx, testdb.Courses, values, extra...)
}

func insertUnit(t *testing.T, tx *gorm.DB, courseID uint, extra ...map[string]any) uint {
	t.Helper()

	values := map[string]any{"course_id": courseID, "unit_name": "単元" + testdb.Unique(t)}

	return insert(t, tx, testdb.Units, values, extra...)
}

func insertQuestion(t *testing.T, tx *gorm.DB, unitID uint, extra ...map[string]any) uint {
	t.Helper()

	values := map[string]any{
		"unit_id": unitID, "question_text": "問題" + testdb.Unique(t), "correct_answer": "1",
	}

	return insert(t, tx, testdb.Questions, values, extra...)
}

func insertChoice(
	t *testing.T, tx *gorm.DB, questionID uint, number int, extra ...map[string]any,
) uint {
	t.Helper()

	values := map[string]any{
		"question_id": questionID, "choice_number": number,
		"choice_text": "選択肢" + strconv.Itoa(number),
	}

	return insert(t, tx, testdb.QuestionChoices, values, extra...)
}

func insertHint(
	t *testing.T, tx *gorm.DB, questionID uint, step int, extra ...map[string]any,
) uint {
	t.Helper()

	values := map[string]any{
		"question_id": questionID, "step_number": step, "hint_text": "ヒント" + strconv.Itoa(step),
	}

	return insert(t, tx, testdb.QuestionHints, values, extra...)
}

func insertExplanation(
	t *testing.T, tx *gorm.DB, questionID uint, kind string, extra ...map[string]any,
) uint {
	t.Helper()

	values := map[string]any{
		"question_id": questionID, "explanation_type": kind, "explanation_text": "解説" + kind,
	}

	return insert(t, tx, testdb.QuestionExplanations, values, extra...)
}
