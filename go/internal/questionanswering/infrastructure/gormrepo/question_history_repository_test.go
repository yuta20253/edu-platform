package gormrepo_test

import (
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// historyData は、解答履歴を作るための利用者・タスク・単元です。
type historyData struct {
	t        *testing.T
	tx       *gorm.DB
	courseID uint
}

func newHistoryData(t *testing.T) historyData {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.QuestionHistories)
	tx := testdb.Begin(t, db)
	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})

	return historyData{t: t, tx: tx, courseID: course}
}

func (d historyData) user() uint {
	d.t.Helper()

	suffix := testdb.Unique(d.t)

	return testdb.Insert(d.t, d.tx, testdb.Users, map[string]any{
		"email": "history" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
}

func (d historyData) task(userID uint) uint {
	d.t.Helper()

	return testdb.Insert(d.t, d.tx, testdb.Tasks,
		map[string]any{"user_id": userID, "title": "タスク", "content": "内容"})
}

func (d historyData) unit() uint {
	d.t.Helper()

	return testdb.Insert(d.t, d.tx, testdb.Units,
		map[string]any{"course_id": d.courseID, "unit_name": "単元"})
}

// answer は、unitID の新しい問題への解答履歴を作ります。
func (d historyData) answer(userID, taskID, unitID uint, extra map[string]any) {
	d.t.Helper()

	question := testdb.Insert(d.t, d.tx, testdb.Questions, map[string]any{
		"unit_id": unitID, "question_text": "問題", "correct_answer": "1",
	})
	choice := testdb.Insert(d.t, d.tx, testdb.QuestionChoices,
		map[string]any{"question_id": question, "choice_number": 1})
	values := map[string]any{
		"user_id": userID, "task_id": taskID, "course_id": d.courseID, "unit_id": unitID,
		"question_id": question, "question_choice_id": choice, "answered_at": time.Now().UTC(),
	}
	for k, v := range extra {
		values[k] = v
	}
	testdb.Insert(d.t, d.tx, testdb.QuestionHistories, values)
}

func TestQuestionHistoryRepository_FindStartedUnitIDs(t *testing.T) {
	d := newHistoryData(t)
	userID, otherID := d.user(), d.user()
	taskID, otherTaskID, emptyTaskID := d.task(userID), d.task(userID), d.task(userID)
	unit1, unit2, otherUnit := d.unit(), d.unit(), d.unit()
	d.answer(userID, taskID, unit1, nil)
	d.answer(userID, taskID, unit1, nil)
	d.answer(userID, taskID, unit2, map[string]any{"deleted_at": time.Now().UTC()})
	d.answer(userID, otherTaskID, otherUnit, nil)
	d.answer(otherID, taskID, otherUnit, nil)
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)

	t.Run("本人のタスクの単元を重複なく返し論理削除を除外しない", func(t *testing.T) {
		got, err := repo.FindStartedUnitIDs(t.Context(), userID, taskID)
		if err != nil {
			t.Fatalf("FindStartedUnitIDs() error = %v", err)
		}
		if want := []uint{unit1, unit2}; !slices.Equal(got.Slice(), want) {
			t.Errorf("FindStartedUnitIDs() = %v, want %v", got.Slice(), want)
		}
	})

	t.Run("解答が無ければ空の集合", func(t *testing.T) {
		got, err := repo.FindStartedUnitIDs(t.Context(), userID, emptyTaskID)
		if err != nil || len(got) != 0 {
			t.Errorf("FindStartedUnitIDs() = %v, %v, want 空", got, err)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		closed := testdb.Open(t)
		sqlDB, err := closed.DB()
		if err == nil {
			err = sqlDB.Close()
		}
		if err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}

		failing := gormrepo.NewQuestionHistoryRepository(closed)
		if _, err = failing.FindStartedUnitIDs(t.Context(), userID, taskID); err == nil {
			t.Error("FindStartedUnitIDs() error = nil, want error")
		}
	})
}
