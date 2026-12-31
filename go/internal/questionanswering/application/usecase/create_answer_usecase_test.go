package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const questionID, choiceID, courseID uint = 11, 101, 2

var answeredNow = time.Date(2051, 6, 10, 3, 0, 0, 0, time.UTC)

func clock() time.Time { return answeredNow }

// inTx は、ctx がトランザクションを持つかを返します。
func inTx(ctx context.Context, db *gorm.DB) bool {
	_, ok := gormtx.DBFromContext(ctx, db).Statement.ConnPool.(gorm.TxCommitter)

	return ok
}

// answerQuestions は、解答の対象の確認の偽物です。
type answerQuestions struct {
	application.QuestionDirectory
	correct              string
	checkErr, targetErr  error
	checked, targetCalls [][]uint
}

func (f *answerQuestions) FindQuestionForAnswerUpdate(
	_ context.Context, questionID, choiceID uint,
) (application.AnswerUpdateTargetRef, error) {
	f.checked = append(f.checked, []uint{questionID, choiceID})

	return application.AnswerUpdateTargetRef{
		SelectedChoiceNumber: 3, CorrectAnswer: f.correct,
	}, f.checkErr
}

func (f *answerQuestions) FindQuestionForAnswer(
	_ context.Context, unitID, questionID, choiceID uint,
) (application.AnswerTargetRef, error) {
	f.targetCalls = append(f.targetCalls, []uint{unitID, questionID, choiceID})

	return application.AnswerTargetRef{
		CourseID: courseID, SelectedChoiceNumber: 3, CorrectAnswer: f.correct,
	}, f.targetErr
}

// answerHistories は、解答履歴の偽物です。
type answerHistories struct {
	repository.QuestionHistoryRepository
	db                           *gorm.DB
	existing                     *entity.QuestionHistory
	createErr, findErr, writeErr error
	created, updated             []*entity.QuestionHistory
	createdInTx, updatedInTx     bool
	findKeys                     [][]uint
}

func (f *answerHistories) Create(ctx context.Context, h *entity.QuestionHistory) error {
	f.createdInTx = inTx(ctx, f.db)
	if f.createErr != nil {
		return f.createErr
	}
	f.created = append(f.created, h)

	return nil
}

type fakeCounter struct {
	repository.TodayAnswerCountRepository
	err         error
	incremented []uint
	inTx        bool
	db          *gorm.DB
	// cancel があれば、加算の開始時に呼び出し元の ctx を取り消し、受け取った ctx の状態を残します。
	cancel context.CancelFunc
	ctxErr error
}

func (f *fakeCounter) Increment(ctx context.Context, userID uint) error {
	f.inTx = inTx(ctx, f.db)
	f.incremented = append(f.incremented, userID)
	if f.cancel != nil {
		f.cancel()
		f.ctxErr = ctx.Err()
	}

	return f.err
}

type createFixture struct {
	db        *gorm.DB
	tasks     *fakeTasks
	questions *answerQuestions
	histories *answerHistories
	counter   *fakeCounter
	logs      *bytes.Buffer
	cmd       dto.CreateAnswerCommand
}

func newCreateFixture(t *testing.T) createFixture {
	t.Helper()

	db := testdb.Open(t)

	return createFixture{
		db:        db,
		tasks:     &fakeTasks{},
		questions: &answerQuestions{correct: "3"},
		histories: &answerHistories{db: db},
		counter:   &fakeCounter{db: db},
		logs:      &bytes.Buffer{},
		cmd: dto.CreateAnswerCommand{
			UserID: userID, TaskID: taskID, UnitID: unitID,
			QuestionID: questionID, QuestionChoiceID: choiceID,
			AnswerText: new("解答"), TimeSpentSec: new(30), ExplanationViewed: true,
		},
	}
}

func (f createFixture) execute(t *testing.T) (dto.AnswerResult, error) {
	t.Helper()

	return f.executeWith(t.Context())
}

func (f createFixture) executeWith(ctx context.Context) (dto.AnswerResult, error) {
	return usecase.NewCreateAnswerUseCase(
		f.tasks, f.questions, f.histories, f.counter, service.NewAnswerJudgePolicy(),
		f.db, clock, slog.New(slog.NewTextHandler(f.logs, nil)),
	).Execute(ctx, f.cmd)
}

func (f createFixture) mustExecute(t *testing.T) dto.AnswerResult {
	t.Helper()

	result, err := f.execute(t)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return result
}

// requireNotSaved は、保存も加算もしていないことを確かめます。
func (f createFixture) requireNotSaved(t *testing.T) {
	t.Helper()

	if len(f.histories.created) != 0 || len(f.counter.incremented) != 0 {
		t.Errorf("保存 = %v, 加算 = %v", f.histories.created, f.counter.incremented)
	}
}

// requireStatus は、err が target に一致する、status のApplication Errorであることを確かめます。
func requireStatus(t *testing.T, err, target error, status int) {
	t.Helper()

	var appErr apperror.AppError
	if !errors.Is(err, target) || !errors.As(err, &appErr) ||
		appErr.StatusCode() != status || appErr.Error() != target.Error() {
		t.Errorf("error = %v, want %v（%d）", err, target, status)
	}
}

// requireMessages は、err が messages を持つ422のApplication Errorであることを確かめます。
func requireMessages(t *testing.T, err error, messages ...string) {
	t.Helper()

	var appErr apperror.AppError
	var list apperror.Messages
	if !errors.As(err, &appErr) || !errors.As(err, &list) {
		t.Fatalf("error = %v, want メッセージを持つApplication Error", err)
	}
	if appErr.StatusCode() != http.StatusUnprocessableEntity ||
		!slices.Equal(list.Messages(), messages) {
		t.Errorf("status = %d, messages = %v, want 422, %v",
			appErr.StatusCode(), list.Messages(), messages)
	}
}

func TestCreateAnswerUseCase_Execute(t *testing.T) {
	t.Run("保存して判定結果を返す", testCreateSaves)
	t.Run("courseIDと解答日時", testCreateCourseAndTime)
	t.Run("任意項目が未指定", testCreateOptional)
	t.Run("当日の解答件数を加算する", testCreateIncrements)
	t.Run("保存後に取り消されても加算する", testCreateIncrementsAfterCancel)
	t.Run("加算の失敗を吸収してログに記録する", testCreateIncrementFails)
	t.Run("入力の失敗を順にまとめて返す", testCreateInputErrors)
	t.Run("識別子が無ければ選択肢を確認しない", testCreateSkipsChoiceCheck)
	t.Run("選択肢の不一致", testCreateChoiceMismatch)
	t.Run("入力の失敗ではタスクを確認しない", testCreateInputStopsEarly)
	t.Run("解答時間が3601", testCreateTooLong)
	t.Run("タスクの不存在", func(t *testing.T) {
		testCreateTaskError(t, domain.ErrTaskNotFound, domain.ErrInvalidTask)
	})
	t.Run("単元の不存在", func(t *testing.T) {
		testCreateTaskError(t, domain.ErrUnitNotFound, domain.ErrInvalidUnit)
	})
	t.Run("問題の不存在", testCreateQuestionMissing)
	t.Run("対象の確認の失敗では保存も加算もしない", testCreateTargetFailures)
	t.Run("保存の失敗では加算しない", testCreateSaveFails)
	t.Run("2件目は保存のエラーを返す", testCreateDuplicate)
	t.Run("正解が整数でない場合は問題の識別子を含める", testCreateInvalidCorrectAnswer)
}

func testCreateSaves(t *testing.T) {
	f := newCreateFixture(t)

	got := f.mustExecute(t)
	if want := (dto.AnswerResult{SelectedAnswer: 3, CorrectAnswer: 3, IsCorrect: true}); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
	if len(f.histories.created) != 1 || !f.histories.createdInTx {
		t.Fatalf("保存 = %v, トランザクション内 = %v", f.histories.created, f.histories.createdInTx)
	}
	h := f.histories.created[0]
	if h.UserID() != userID || h.TaskID() != taskID || h.UnitID() != unitID ||
		h.QuestionID() != questionID || h.QuestionChoiceID() != choiceID || !h.IsCorrect() ||
		h.AnswerText() == nil || *h.AnswerText() != "解答" || !h.ExplanationViewed() ||
		h.TimeSpentSec().Value() == nil || *h.TimeSpentSec().Value() != 30 {
		t.Errorf("history = %+v", h)
	}
	if !slices.Equal(f.tasks.verified, []scope{{userID, taskID, unitID}}) ||
		!slices.Equal(f.questions.targetCalls[0], []uint{unitID, questionID, choiceID}) {
		t.Errorf("確認 = %v, 対象 = %v", f.tasks.verified, f.questions.targetCalls)
	}

	wrong := newCreateFixture(t)
	wrong.questions.correct = "1"
	got = wrong.mustExecute(t)
	if want := (dto.AnswerResult{SelectedAnswer: 3, CorrectAnswer: 1}); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func testCreateCourseAndTime(t *testing.T) {
	f := newCreateFixture(t)
	f.mustExecute(t)

	h := f.histories.created[0]
	if h.CourseID() != courseID || !h.AnsweredAt().Value().Equal(answeredNow) {
		t.Errorf("courseID = %d, answeredAt = %v", h.CourseID(), h.AnsweredAt().Value())
	}
}

func testCreateOptional(t *testing.T) {
	f := newCreateFixture(t)
	f.cmd.AnswerText, f.cmd.TimeSpentSec, f.cmd.ExplanationViewed = nil, nil, false
	f.mustExecute(t)

	h := f.histories.created[0]
	if h.AnswerText() != nil || !h.TimeSpentSec().IsZero() || h.ExplanationViewed() {
		t.Errorf("history = %+v", h)
	}
}

func testCreateIncrements(t *testing.T) {
	f := newCreateFixture(t)
	f.mustExecute(t)

	if !slices.Equal(f.counter.incremented, []uint{userID}) || f.counter.inTx {
		t.Errorf("加算 = %v, トランザクション内 = %v", f.counter.incremented, f.counter.inTx)
	}
}

func testCreateIncrementsAfterCancel(t *testing.T) {
	f := newCreateFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.counter.cancel = cancel

	if _, err := f.executeWith(ctx); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !slices.Equal(f.counter.incremented, []uint{userID}) || f.counter.ctxErr != nil {
		t.Errorf("加算 = %v, 加算の ctx.Err() = %v", f.counter.incremented, f.counter.ctxErr)
	}
}

func testCreateIncrementFails(t *testing.T) {
	f := newCreateFixture(t)
	f.counter.err = errors.New("Redisに接続できません")

	got := f.mustExecute(t)
	if !got.IsCorrect || len(f.histories.created) != 1 {
		t.Errorf("result = %+v, 保存 = %v", got, f.histories.created)
	}
	log := f.logs.String()
	if !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "Redisに接続できません") {
		t.Errorf("log = %q", log)
	}
}

func testCreateInputErrors(t *testing.T) {
	f := newCreateFixture(t)
	f.cmd.TimeSpentSec = new(-1)
	f.cmd.QuestionID, f.cmd.QuestionChoiceID = 0, 0

	_, err := f.execute(t)
	requireMessages(t, err, domain.ErrTimeSpentSecNegative.Error(),
		domain.ErrQuestionIDRequired.Error(), domain.ErrQuestionChoiceIDRequired.Error())

	both := newCreateFixture(t)
	both.cmd.TimeSpentSec = new(3601)
	both.questions.checkErr = domain.ErrInvalidQuestionChoice

	_, err = both.execute(t)
	requireMessages(t, err, domain.ErrTimeSpentSecTooLarge.Error(),
		domain.ErrInvalidQuestionChoice.Error())
}

func testCreateSkipsChoiceCheck(t *testing.T) {
	for _, ids := range [][2]uint{{0, choiceID}, {questionID, 0}} {
		f := newCreateFixture(t)
		f.cmd.QuestionID, f.cmd.QuestionChoiceID = ids[0], ids[1]

		if _, err := f.execute(t); err == nil || len(f.questions.checked) != 0 {
			t.Errorf("error = %v, 確認 = %v", err, f.questions.checked)
		}
	}
}

func testCreateChoiceMismatch(t *testing.T) {
	f := newCreateFixture(t)
	f.questions.checkErr = domain.ErrInvalidQuestionChoice

	_, err := f.execute(t)
	requireMessages(t, err, domain.ErrInvalidQuestionChoice.Error())
	if !errors.Is(err, domain.ErrInvalidQuestionChoice) {
		t.Errorf("error = %v", err)
	}
	f.requireNotSaved(t)

	// 対象の確認の段で不一致になる場合
	later := newCreateFixture(t)
	later.questions.targetErr = domain.ErrInvalidQuestionChoice

	_, err = later.execute(t)
	requireStatus(t, err, domain.ErrInvalidQuestionChoice, http.StatusUnprocessableEntity)
}

func testCreateInputStopsEarly(t *testing.T) {
	f := newCreateFixture(t)
	f.cmd.QuestionID = 0

	_, err := f.execute(t)
	if err == nil || len(f.tasks.verified) != 0 || len(f.questions.targetCalls) != 0 {
		t.Errorf("error = %v, 確認 = %v, 対象 = %v",
			err, f.tasks.verified, f.questions.targetCalls)
	}
	f.requireNotSaved(t)
}

func testCreateTooLong(t *testing.T) {
	f := newCreateFixture(t)
	f.cmd.TimeSpentSec = new(3601)

	_, err := f.execute(t)
	requireMessages(t, err, domain.ErrTimeSpentSecTooLarge.Error())
	if !errors.Is(err, domain.ErrInvalidTimeSpentSec) {
		t.Errorf("error = %v", err)
	}
	f.requireNotSaved(t)
}

func testCreateTaskError(t *testing.T, found, want error) {
	t.Helper()

	f := newCreateFixture(t)
	f.tasks.err = found

	_, err := f.execute(t)
	requireStatus(t, err, want, http.StatusUnprocessableEntity)
	if errors.Is(err, found) {
		t.Errorf("error = %v が %v に一致します", err, found)
	}
	f.requireNotSaved(t)
}

func testCreateQuestionMissing(t *testing.T) {
	f := newCreateFixture(t)
	f.questions.targetErr = domain.ErrInvalidQuestion

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrInvalidQuestion, http.StatusUnprocessableEntity)
}

func testCreateTargetFailures(t *testing.T) {
	cause := errors.New("取得に失敗しました")
	for name, breakIt := range map[string]func(createFixture){
		"選択肢":  func(f createFixture) { f.questions.checkErr = cause },
		"タスク":  func(f createFixture) { f.tasks.err = cause },
		"問題":   func(f createFixture) { f.questions.targetErr = cause },
		"問題不正": func(f createFixture) { f.questions.targetErr = domain.ErrInvalidQuestion },
	} {
		f := newCreateFixture(t)
		breakIt(f)

		_, err := f.execute(t)
		var appErr apperror.AppError
		if name != "問題不正" && (!errors.Is(err, cause) || errors.As(err, &appErr)) {
			t.Errorf("%s: error = %v, want %v をそのまま", name, err, cause)
		}
		f.requireNotSaved(t)
	}
}

func testCreateSaveFails(t *testing.T) {
	f := newCreateFixture(t)
	f.histories.createErr = errors.New("保存に失敗しました")

	_, err := f.execute(t)
	if !errors.Is(err, f.histories.createErr) || len(f.counter.incremented) != 0 {
		t.Errorf("error = %v, 加算 = %v", err, f.counter.incremented)
	}
}

func testCreateDuplicate(t *testing.T) {
	f := newCreateFixture(t)
	f.histories.createErr = gorm.ErrDuplicatedKey

	_, err := f.execute(t)
	var appErr apperror.AppError
	if !errors.Is(err, gorm.ErrDuplicatedKey) || errors.As(err, &appErr) {
		t.Errorf("error = %v, want 変換しない保存のエラー", err)
	}
	if len(f.counter.incremented) != 0 {
		t.Errorf("加算 = %v", f.counter.incremented)
	}
}

func testCreateInvalidCorrectAnswer(t *testing.T) {
	f := newCreateFixture(t)
	f.questions.correct = "A"

	_, err := f.execute(t)
	var appErr apperror.AppError
	if !errors.Is(err, domain.ErrInvalidCorrectAnswer) || errors.As(err, &appErr) ||
		!strings.Contains(err.Error(), "question_id=11") {
		t.Errorf("error = %v", err)
	}
	f.requireNotSaved(t)
}
