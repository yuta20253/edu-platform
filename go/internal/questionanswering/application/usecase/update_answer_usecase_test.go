package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// FindByAnswerKey は、existing の利用者にだけ existing を返します。
func (f *answerHistories) FindByAnswerKey(
	_ context.Context, userID, taskID, unitID, questionID uint,
) (*entity.QuestionHistory, error) {
	f.findKeys = append(f.findKeys, []uint{userID, taskID, unitID, questionID})
	if f.findErr != nil {
		return nil, f.findErr
	}
	if f.existing == nil || f.existing.UserID() != userID {
		return nil, domain.ErrQuestionHistoryNotFound
	}

	return f.existing, nil
}

func (f *answerHistories) Update(ctx context.Context, h *entity.QuestionHistory) error {
	f.updatedInTx = inTx(ctx, f.db)
	if f.writeErr != nil {
		return f.writeErr
	}
	f.updated = append(f.updated, h)

	return nil
}

var firstAnsweredAt = time.Date(2051, 1, 1, 0, 0, 0, 0, time.UTC)

type updateFixture struct {
	createFixture
	cmd dto.UpdateAnswerCommand
}

func newUpdateFixture(t *testing.T) updateFixture {
	t.Helper()

	at, err := valueobject.NewAnsweredAt(firstAnsweredAt)
	if err != nil {
		t.Fatalf("NewAnsweredAt() error = %v", err)
	}
	f := updateFixture{
		createFixture: newCreateFixture(t),
		cmd: dto.UpdateAnswerCommand{
			UserID: userID, TaskID: taskID, UnitID: unitID,
			QuestionID: questionID, QuestionChoiceID: choiceID,
			AnswerText: new("直した解答"), TimeSpentSec: new(45), ExplanationViewed: true,
		},
	}
	f.histories.existing = entity.ReconstructQuestionHistory(
		9, userID, taskID, courseID, unitID, questionID, 100, nil,
		valueobject.TimeSpentSec{}, false, false, at,
	)

	return f
}

func (f updateFixture) execute(t *testing.T) (dto.AnswerResult, error) {
	t.Helper()

	return usecase.NewUpdateAnswerUseCase(
		f.questions, f.histories, service.NewAnswerJudgePolicy(), f.db, clock,
	).Execute(t.Context(), f.cmd)
}

func (f updateFixture) mustExecute(t *testing.T) dto.AnswerResult {
	t.Helper()

	result, err := f.execute(t)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return result
}

func TestUpdateAnswerUseCase_Execute(t *testing.T) {
	t.Run("更新して判定結果を返す", testUpdateSaves)
	t.Run("解答日時を上書きする", testUpdateOverwritesTime)
	t.Run("加算もタスクの確認もしない", testUpdateHasNoCounterNorTasks)
	t.Run("削除済みの問題も更新できる", testUpdateDeletedQuestion)
	t.Run("入力の失敗では履歴を検索しない", testUpdateInputErrors)
	t.Run("履歴が無ければ更新しない", testUpdateNotFound)
	t.Run("他の操作者の履歴は見つからない", testUpdateOtherUser)
	t.Run("保存や取得の失敗はそのまま返す", testUpdateFailures)
}

func testUpdateSaves(t *testing.T) {
	f := newUpdateFixture(t)

	got := f.mustExecute(t)
	if want := (dto.AnswerResult{SelectedAnswer: 3, CorrectAnswer: 3, IsCorrect: true}); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
	if len(f.histories.updated) != 1 || !f.histories.updatedInTx {
		t.Fatalf("更新 = %v, トランザクション内 = %v", f.histories.updated, f.histories.updatedInTx)
	}
	h := f.histories.updated[0]
	if h.ID() != 9 || h.QuestionChoiceID() != choiceID || !h.IsCorrect() ||
		h.AnswerText() == nil || *h.AnswerText() != "直した解答" || !h.ExplanationViewed() ||
		h.TimeSpentSec().Value() == nil || *h.TimeSpentSec().Value() != 45 {
		t.Errorf("history = %+v", h)
	}
	want := []uint{userID, taskID, unitID, questionID}
	if !slices.Equal(f.histories.findKeys[0], want) {
		t.Errorf("検索 = %v, want %v", f.histories.findKeys, want)
	}
}

func testUpdateOverwritesTime(t *testing.T) {
	f := newUpdateFixture(t)
	f.mustExecute(t)

	if got := f.histories.updated[0].AnsweredAt().Value(); !got.Equal(answeredNow) {
		t.Errorf("answeredAt = %v, want %v", got, answeredNow)
	}
}

// 加算とタスクの確認の手段を持たないことを確かめます。
func testUpdateHasNoCounterNorTasks(t *testing.T) {
	forbidden := []reflect.Type{
		reflect.TypeFor[repository.TodayAnswerCountRepository](),
		reflect.TypeFor[application.TaskUnitDirectory](),
	}
	for field := range reflect.TypeFor[usecase.UpdateAnswerUseCase]().Fields() {
		if slices.Contains(forbidden, field.Type) {
			t.Errorf("UpdateAnswerUseCase が %v を持っています", field.Type)
		}
	}
}

func testUpdateDeletedQuestion(t *testing.T) {
	f := newUpdateFixture(t)
	// 削除済みの問題は、登録の対象の確認では見つからない
	f.questions.targetErr = domain.ErrInvalidQuestion

	f.mustExecute(t)
	if len(f.histories.updated) != 1 || len(f.questions.targetCalls) != 0 {
		t.Errorf("更新 = %v, 対象の確認 = %v", f.histories.updated, f.questions.targetCalls)
	}
}

func testUpdateInputErrors(t *testing.T) {
	f := newUpdateFixture(t)
	f.cmd.TimeSpentSec = new(3601)
	f.questions.checkErr = domain.ErrInvalidQuestionChoice

	_, err := f.execute(t)
	requireMessages(t, err, domain.ErrTimeSpentSecTooLarge.Error(),
		domain.ErrInvalidQuestionChoice.Error())
	if len(f.histories.findKeys) != 0 || len(f.histories.updated) != 0 {
		t.Errorf("検索 = %v, 更新 = %v", f.histories.findKeys, f.histories.updated)
	}

	missing := newUpdateFixture(t)
	missing.cmd.QuestionID, missing.cmd.QuestionChoiceID = 0, 0

	_, err = missing.execute(t)
	requireMessages(t, err, domain.ErrQuestionIDRequired.Error(),
		domain.ErrQuestionChoiceIDRequired.Error())
	if len(missing.histories.findKeys) != 0 {
		t.Errorf("検索 = %v", missing.histories.findKeys)
	}
}

func testUpdateNotFound(t *testing.T) {
	f := newUpdateFixture(t)
	f.histories.existing = nil

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrQuestionHistoryNotFound, http.StatusUnprocessableEntity)
	if len(f.histories.updated) != 0 {
		t.Errorf("更新 = %v", f.histories.updated)
	}
}

func testUpdateOtherUser(t *testing.T) {
	f := newUpdateFixture(t)
	f.cmd.UserID = userID + 1

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrQuestionHistoryNotFound, http.StatusUnprocessableEntity)
	if len(f.histories.updated) != 0 {
		t.Errorf("更新 = %v", f.histories.updated)
	}
}

func testUpdateFailures(t *testing.T) {
	cause := errors.New("接続に失敗しました")
	for name, breakIt := range map[string]func(updateFixture){
		"取得": func(f updateFixture) { f.histories.findErr = cause },
		"保存": func(f updateFixture) { f.histories.writeErr = cause },
	} {
		f := newUpdateFixture(t)
		breakIt(f)

		if _, err := f.execute(t); !errors.Is(err, cause) {
			t.Errorf("%s: Execute() error = %v, want %v", name, err, cause)
		}
	}

	f := newUpdateFixture(t)
	f.questions.correct = "A"
	if _, err := f.execute(t); !errors.Is(err, domain.ErrInvalidCorrectAnswer) {
		t.Errorf("Execute() error = %v, want %v", err, domain.ErrInvalidCorrectAnswer)
	}
}
