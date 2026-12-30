package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

const userID, taskID, unitID uint = 7, 5, 3

// scope は、対象の確認・解答履歴の検索に渡された識別子です。
type scope struct{ userID, taskID, unitID uint }

type fakeTasks struct {
	application.TaskUnitDirectory
	err      error
	verified []scope
}

func (f *fakeTasks) VerifyTaskUnit(_ context.Context, taskID, unitID, userID uint) error {
	f.verified = append(f.verified, scope{userID, taskID, unitID})

	return f.err
}

type fakeQuestions struct {
	application.QuestionDirectory
	questions            []application.QuestionRef
	numbers              map[uint]*int
	listErr, numberErr   error
	listedUnits          []uint
	requestedChoiceCalls [][]uint
}

func (f *fakeQuestions) FindUnitQuestions(
	_ context.Context, unitID uint,
) ([]application.QuestionRef, error) {
	f.listedUnits = append(f.listedUnits, unitID)

	return f.questions, f.listErr
}

func (f *fakeQuestions) FindChoiceNumbers(
	_ context.Context, ids []uint,
) (map[uint]*int, error) {
	f.requestedChoiceCalls = append(f.requestedChoiceCalls, ids)

	return f.numbers, f.numberErr
}

type fakeHistories struct {
	repository.QuestionHistoryRepository
	answered           valueobject.QuestionIDSet
	histories          []*entity.QuestionHistory
	answeredErr        error
	findErr            error
	answeredScopes     []scope
	findScopes         []scope
	requestedQuestions []valueobject.QuestionIDSet
}

func (f *fakeHistories) FindAnsweredQuestionIDs(
	_ context.Context, userID, taskID, unitID uint,
) (valueobject.QuestionIDSet, error) {
	f.answeredScopes = append(f.answeredScopes, scope{userID, taskID, unitID})

	return f.answered, f.answeredErr
}

func (f *fakeHistories) FindByQuestionIDs(
	_ context.Context, userID, taskID, unitID uint, ids valueobject.QuestionIDSet,
) ([]*entity.QuestionHistory, error) {
	f.findScopes = append(f.findScopes, scope{userID, taskID, unitID})
	f.requestedQuestions = append(f.requestedQuestions, ids)

	return f.histories, f.findErr
}

func question(id uint) application.QuestionRef {
	return application.QuestionRef{
		ID: id, UnitID: unitID, CourseID: 2, QuestionText: "問題", CorrectAnswer: "1",
		Hints: []application.QuestionHintRef{
			{ID: id * 10, QuestionID: id, StepNumber: new(1), HintText: new("ヒント")},
		},
		Choices: []application.QuestionChoiceRef{
			{ID: id * 100, QuestionID: id, ChoiceNumber: new(1), ChoiceText: new("選択肢")},
		},
	}
}

var listQuery = dto.ListQuestionsQuery{UserID: userID, TaskID: taskID, UnitID: unitID}

type listFixture struct {
	tasks     *fakeTasks
	questions *fakeQuestions
	histories *fakeHistories
}

func newListFixture() listFixture {
	return listFixture{
		tasks: &fakeTasks{},
		questions: &fakeQuestions{
			questions: []application.QuestionRef{question(1), question(2)},
		},
		histories: &fakeHistories{answered: valueobject.NewQuestionIDSet([]uint{2})},
	}
}

func (f listFixture) execute(t *testing.T) ([]dto.QuestionListItem, error) {
	t.Helper()

	return usecase.NewListQuestionsUseCase(f.tasks, f.questions, f.histories).
		Execute(t.Context(), listQuery)
}

func (f listFixture) mustExecute(t *testing.T) []dto.QuestionListItem {
	t.Helper()

	items, err := f.execute(t)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return items
}

func TestListQuestionsUseCase_Execute(t *testing.T) {
	t.Run("解答済みの問題にAnsweredが付く", func(t *testing.T) {
		items := newListFixture().mustExecute(t)
		if len(items) != 2 || items[1].ID != 2 || !items[1].Answered {
			t.Errorf("items = %+v", items)
		}
	})

	t.Run("未解答はAnsweredが偽", func(t *testing.T) {
		items := newListFixture().mustExecute(t)
		if len(items) != 2 || items[0].ID != 1 || items[0].Answered {
			t.Errorf("items = %+v", items)
		}
	})

	t.Run("正解を持たない", func(t *testing.T) {
		if _, ok := reflect.TypeFor[dto.QuestionListItem]().FieldByName("CorrectAnswer"); ok {
			t.Error("QuestionListItem が CorrectAnswer を持っています")
		}
	})

	t.Run("問題が0件は空のスライス", func(t *testing.T) {
		f := newListFixture()
		f.questions.questions = nil

		items := f.mustExecute(t)
		if items == nil || len(items) != 0 {
			t.Errorf("items = %#v, want 空のスライス", items)
		}
	})

	t.Run("ヒントと選択肢を変換する", testListConversion)
	t.Run("タスクが無い", func(t *testing.T) { testListTargetError(t, domain.ErrTaskNotFound) })
	t.Run("単元が紐づかない", func(t *testing.T) { testListTargetError(t, domain.ErrUnitNotFound) })
	t.Run("確認に失敗したら取得しない", testListStopsOnVerifyError)
	t.Run("識別子を渡す", testListPassesIDs)
	t.Run("取得に失敗したらエラー", testListFetchErrors)
}

func testListConversion(t *testing.T) {
	got := newListFixture().mustExecute(t)[0]
	want := dto.QuestionListItem{
		ID: 1, UnitID: unitID, CourseID: 2, QuestionText: "問題",
		Hints: []dto.QuestionHintItem{
			{ID: 10, QuestionID: 1, StepNumber: new(1), HintText: new("ヒント")},
		},
		Choices: []dto.QuestionChoiceItem{
			{ID: 100, QuestionID: 1, ChoiceNumber: new(1), ChoiceText: new("選択肢")},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("item = %+v, want %+v", got, want)
	}
}

func testListTargetError(t *testing.T, target error) {
	t.Helper()

	f := newListFixture()
	f.tasks.err = target

	if _, err := f.execute(t); !errors.Is(err, target) {
		t.Errorf("Execute() error = %v, want %v", err, target)
	}
}

func testListStopsOnVerifyError(t *testing.T) {
	f := newListFixture()
	f.tasks.err = domain.ErrTaskNotFound

	_, err := f.execute(t)
	if err == nil || len(f.questions.listedUnits) != 0 || len(f.histories.answeredScopes) != 0 {
		t.Errorf("error = %v, 問題の取得 = %v, 履歴の取得 = %v",
			err, f.questions.listedUnits, f.histories.answeredScopes)
	}
}

func testListPassesIDs(t *testing.T) {
	f := newListFixture()
	f.mustExecute(t)

	want := []scope{{userID, taskID, unitID}}
	if !reflect.DeepEqual(f.histories.answeredScopes, want) ||
		!reflect.DeepEqual(f.tasks.verified, want) ||
		!reflect.DeepEqual(f.questions.listedUnits, []uint{unitID}) {
		t.Errorf("履歴 = %v, 確認 = %v, 単元 = %v",
			f.histories.answeredScopes, f.tasks.verified, f.questions.listedUnits)
	}
}

func testListFetchErrors(t *testing.T) {
	cause := errors.New("取得に失敗しました")
	for name, breakIt := range map[string]func(listFixture){
		"問題":   func(f listFixture) { f.questions.listErr = cause },
		"解答履歴": func(f listFixture) { f.histories.answeredErr = cause },
	} {
		f := newListFixture()
		breakIt(f)

		if _, err := f.execute(t); !errors.Is(err, cause) {
			t.Errorf("%s: Execute() error = %v, want %v", name, err, cause)
		}
	}
}
