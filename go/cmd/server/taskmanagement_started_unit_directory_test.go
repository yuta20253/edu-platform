package main

import (
	"context"
	"log/slog"
	"maps"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

func TestTaskStartedUnitDirectory(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.QuestionHistories)
	tx := testdb.Begin(t, db)

	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "started" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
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
	directory := newTaskStartedUnitDirectory()
	directory.questionAnsweringContext = questionanswering.NewContext(
		tx, slog.New(slog.DiscardHandler), nil, time.Now, nil, nil, nil)

	got, err := directory.FindStartedUnitIDsByTaskID(t.Context(), taskID, userID)
	if err != nil || !maps.Equal(got, taskmanagement.NewUnitIDSet([]uint{unit})) {
		t.Errorf("FindStartedUnitIDsByTaskID() = %v, %v, want %d", got, err, unit)
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = directory.FindStartedUnitIDsByTaskID(canceled, taskID, userID); err == nil {
		t.Error("FindStartedUnitIDsByTaskID() error = nil, want error")
	}
}
