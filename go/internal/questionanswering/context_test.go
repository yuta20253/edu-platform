package questionanswering_test

import (
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestContext_FindStartedUnitIDs(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.QuestionHistories)
	tx := testdb.Begin(t, db)

	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "qa" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
	taskID := testdb.Insert(t, tx, testdb.Tasks,
		map[string]any{"user_id": userID, "title": "タスク", "content": "内容"})
	subject := testdb.Insert(t, tx, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	question := testdb.Insert(t, tx, testdb.Questions, map[string]any{
		"unit_id": unit, "question_text": "問題", "correct_answer": "1",
	})
	choice := testdb.Insert(t, tx, testdb.QuestionChoices,
		map[string]any{"question_id": question, "choice_number": 1})
	testdb.Insert(t, tx, testdb.QuestionHistories, map[string]any{
		"user_id": userID, "task_id": taskID, "course_id": course, "unit_id": unit,
		"question_id": question, "question_choice_id": choice, "answered_at": time.Now().UTC(),
	})

	got, err := questionanswering.NewContext(tx).FindStartedUnitIDs(t.Context(), userID, taskID)
	if err != nil {
		t.Fatalf("FindStartedUnitIDs() error = %v", err)
	}
	if want := []uint{unit}; !slices.Equal(got, want) {
		t.Errorf("FindStartedUnitIDs() = %v, want %v", got, want)
	}

	closed := testdb.Open(t)
	sqlDB, err := closed.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}
	failing := questionanswering.NewContext(closed)
	if _, err = failing.FindStartedUnitIDs(t.Context(), userID, taskID); err == nil {
		t.Error("FindStartedUnitIDs() error = nil, want error")
	}
}
