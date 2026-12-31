package usecase_test

import (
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
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// history は、questionID の問題へ choiceID の選択肢で解答した履歴を返します。
func history(
	t *testing.T, questionID, choiceID uint, isCorrect bool, seconds int,
) *entity.QuestionHistory {
	t.Helper()

	spent, err := valueobject.NewTimeSpentSec(&seconds)
	if err != nil {
		t.Fatalf("NewTimeSpentSec() error = %v", err)
	}
	answeredAt, err := valueobject.NewAnsweredAt(time.Now())
	if err != nil {
		t.Fatalf("NewAnsweredAt() error = %v", err)
	}

	return entity.ReconstructQuestionHistory(
		1, userID, taskID, 2, unitID, questionID, choiceID, nil,
		spent, isCorrect, false, answeredAt)
}

type confirmationFixture struct {
	tasks     *fakeTasks
	questions *fakeQuestions
	histories *fakeHistories
	answered  []uint
	inputErr  error
}

// newConfirmationFixture は、問題1・2のうち、問題1に解答履歴があるデータです。
func newConfirmationFixture(t *testing.T) confirmationFixture {
	t.Helper()

	return confirmationFixture{
		tasks: &fakeTasks{},
		questions: &fakeQuestions{
			questions: []application.QuestionRef{question(1), question(2)},
			numbers:   map[uint]*int{100: new(3)},
		},
		histories: &fakeHistories{
			histories: []*entity.QuestionHistory{history(t, 1, 100, true, 30)},
		},
		answered: []uint{1},
	}
}

func (f confirmationFixture) execute(t *testing.T) ([]dto.ConfirmationItem, error) {
	t.Helper()

	return usecase.NewShowConfirmationUseCase(f.tasks, f.questions, f.histories).Execute(
		t.Context(), dto.ShowConfirmationQuery{
			UserID: userID, TaskID: taskID, UnitID: unitID,
			AnsweredQuestionIDs: valueobject.NewQuestionIDSet(f.answered),
			InputError:          f.inputErr,
		})
}

func (f confirmationFixture) mustExecute(t *testing.T) []dto.ConfirmationItem {
	t.Helper()

	items, err := f.execute(t)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return items
}

func unanswered(questionID uint) dto.ConfirmationItem {
	return dto.ConfirmationItem{
		QuestionID: questionID, QuestionText: "問題", Status: "unanswered",
	}
}

func TestShowConfirmationUseCase_Execute(t *testing.T) {
	t.Run("単元のすべての問題を返す", func(t *testing.T) {
		f := newConfirmationFixture(t)

		items := f.mustExecute(t)
		if len(items) != 2 || items[0].QuestionID != 1 || items[1].QuestionID != 2 {
			t.Errorf("items = %+v", items)
		}
		want := []scope{{userID, taskID, unitID}}
		if !reflect.DeepEqual(f.tasks.verified, want) ||
			!reflect.DeepEqual(f.histories.findScopes, want) ||
			!reflect.DeepEqual(f.histories.requestedQuestions,
				[]valueobject.QuestionIDSet{valueobject.NewQuestionIDSet([]uint{1})}) {
			t.Errorf("確認 = %v, 履歴 = %v %v", f.tasks.verified,
				f.histories.findScopes, f.histories.requestedQuestions)
		}
	})

	t.Run("履歴がある問題はanswered", func(t *testing.T) {
		got := newConfirmationFixture(t).mustExecute(t)[0]
		want := dto.ConfirmationItem{
			QuestionID: 1, QuestionText: "問題", CorrectAnswer: new("1"), IsCorrect: new(true),
			SelectedChoiceNumber: new(3), Status: "answered", TimeSpentSec: new(30),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("item = %+v, want %+v", got, want)
		}
	})

	t.Run("履歴が無い問題はunanswered", func(t *testing.T) {
		got := newConfirmationFixture(t).mustExecute(t)[1]
		if !reflect.DeepEqual(got, unanswered(2)) {
			t.Errorf("item = %+v", got)
		}
	})

	t.Run("指定が空なら履歴を取得しない", testConfirmationNoAnswered)
	t.Run("履歴の無い指定はunanswered", testConfirmationMissingHistory)
	t.Run("履歴が複数なら後勝ち", testConfirmationLastHistoryWins)
	t.Run("番号はまとめて1回で取得する", testConfirmationNumbersAtOnce)
	t.Run("削除済みの選択肢も番号を返す", testConfirmationDeletedChoice)
	t.Run("確認に失敗したらエラー", testConfirmationTargetError)
	t.Run("取得に失敗したらエラー", testConfirmationFetchErrors)
	t.Run("入力の不備は対象の確認の後に返す", testConfirmationInputError)
}

func testConfirmationNoAnswered(t *testing.T) {
	f := newConfirmationFixture(t)
	f.answered = nil

	items := f.mustExecute(t)
	want := []dto.ConfirmationItem{unanswered(1), unanswered(2)}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("items = %+v, want %+v", items, want)
	}
	if len(f.histories.findScopes) != 0 || len(f.questions.requestedChoiceCalls) != 0 {
		t.Errorf("履歴の取得 = %v, 番号の取得 = %v",
			f.histories.findScopes, f.questions.requestedChoiceCalls)
	}
}

func testConfirmationMissingHistory(t *testing.T) {
	f := newConfirmationFixture(t)
	f.answered = []uint{2}
	f.histories.histories = nil

	items := f.mustExecute(t)
	if len(items) != 2 || !reflect.DeepEqual(items[1], unanswered(2)) {
		t.Errorf("items = %+v", items)
	}
	// 解答履歴が無ければ番号を引かない
	if len(f.questions.requestedChoiceCalls) != 0 {
		t.Errorf("番号の取得 = %v", f.questions.requestedChoiceCalls)
	}
}

func testConfirmationLastHistoryWins(t *testing.T) {
	f := newConfirmationFixture(t)
	f.questions.numbers = map[uint]*int{100: new(3), 101: new(4)}
	f.histories.histories = []*entity.QuestionHistory{
		history(t, 1, 100, true, 30), history(t, 1, 101, false, 40),
	}

	got := f.mustExecute(t)[0]
	if got.IsCorrect == nil || *got.IsCorrect || got.SelectedChoiceNumber == nil ||
		*got.SelectedChoiceNumber != 4 || got.TimeSpentSec == nil || *got.TimeSpentSec != 40 {
		t.Errorf("item = %+v", got)
	}
}

func testConfirmationNumbersAtOnce(t *testing.T) {
	f := newConfirmationFixture(t)
	f.answered = []uint{1, 2}
	f.histories.histories = []*entity.QuestionHistory{
		history(t, 1, 100, true, 30), history(t, 2, 200, true, 30),
	}

	f.mustExecute(t)

	if len(f.questions.requestedChoiceCalls) != 1 {
		t.Fatalf("番号の取得 = %v, want 1回", f.questions.requestedChoiceCalls)
	}
	ids := slices.Sorted(slices.Values(f.questions.requestedChoiceCalls[0]))
	if !slices.Equal(ids, []uint{100, 200}) {
		t.Errorf("番号の取得の引数 = %v", ids)
	}
}

// 削除済みの選択肢は、問題の選択肢の一覧に含まれず、番号の取得だけが返します。
func testConfirmationDeletedChoice(t *testing.T) {
	f := newConfirmationFixture(t)
	f.questions.numbers = map[uint]*int{999: new(2)}
	f.histories.histories = []*entity.QuestionHistory{history(t, 1, 999, false, 30)}

	got := f.mustExecute(t)[0]
	if got.SelectedChoiceNumber == nil || *got.SelectedChoiceNumber != 2 {
		t.Errorf("item = %+v", got)
	}
}

func testConfirmationTargetError(t *testing.T) {
	for _, target := range []error{domain.ErrTaskNotFound, domain.ErrUnitNotFound} {
		f := newConfirmationFixture(t)
		f.tasks.err = target

		_, err := f.execute(t)

		var appErr apperror.AppError
		if !errors.As(err, &appErr) || appErr.StatusCode() != http.StatusNotFound ||
			!errors.Is(err, target) {
			t.Errorf("Execute() error = %v, want 404の%v", err, target)
		}
		if len(f.questions.listedUnits) != 0 || len(f.histories.findScopes) != 0 {
			t.Errorf("確認の失敗の後に取得しています")
		}
	}
}

func testConfirmationInputError(t *testing.T) {
	inputErr := errors.New("入力が不正です")

	for _, target := range []error{nil, domain.ErrTaskNotFound, domain.ErrUnitNotFound} {
		f := newConfirmationFixture(t)
		f.tasks.err = target
		f.inputErr = inputErr

		_, err := f.execute(t)

		// 対象が無ければ、入力の不備より対象のエラーが先
		want := target
		if target == nil {
			want = inputErr
		}
		if !errors.Is(err, want) || len(f.tasks.verified) != 1 {
			t.Errorf("Execute() error = %v, want %v", err, want)
		}
		if len(f.questions.listedUnits) != 0 || len(f.histories.findScopes) != 0 {
			t.Errorf("入力の不備の後に取得しています")
		}
	}
}

func testConfirmationFetchErrors(t *testing.T) {
	cause := errors.New("取得に失敗しました")
	for name, breakIt := range map[string]func(confirmationFixture){
		"問題":   func(f confirmationFixture) { f.questions.listErr = cause },
		"解答履歴": func(f confirmationFixture) { f.histories.findErr = cause },
		"番号":   func(f confirmationFixture) { f.questions.numberErr = cause },
	} {
		f := newConfirmationFixture(t)
		breakIt(f)

		if _, err := f.execute(t); !errors.Is(err, cause) {
			t.Errorf("%s: Execute() error = %v, want %v", name, err, cause)
		}
	}
}
