// Package application は、question-answering Context のユースケースの層です。
// 他Contextへの依存のインターフェースと、受け渡しに使う型を宣言します。
package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// TaskRef は、提出の判定に使うタスクの情報です。目標が無い場合、GoalID は nil です。
type TaskRef struct {
	AlreadyCompleted bool
	GoalID           *uint
}

// QuestionRef は、問題の情報です。
type QuestionRef struct {
	ID            uint
	UnitID        uint
	CourseID      uint
	QuestionText  string
	CorrectAnswer string
	Hints         []QuestionHintRef
	Choices       []QuestionChoiceRef
}

// QuestionHintRef は、問題のヒントです。
type QuestionHintRef struct {
	ID         uint
	QuestionID uint
	StepNumber *int
	HintText   *string
}

// QuestionChoiceRef は、問題の選択肢です。
type QuestionChoiceRef struct {
	ID           uint
	QuestionID   uint
	ChoiceNumber *int
	ChoiceText   *string
}

// AnswerTargetRef は、解答の登録の判定に使う値です。
type AnswerTargetRef struct {
	CourseID             uint
	SelectedChoiceNumber int
	CorrectAnswer        string
}

// AnswerUpdateTargetRef は、解答の更新の判定に使う値です。
type AnswerUpdateTargetRef struct {
	SelectedChoiceNumber int
	CorrectAnswer        string
}

// TaskUnitDirectory は、タスクを管理する Context への参照です。
type TaskUnitDirectory interface {
	// VerifyTaskUnit は、タスクが利用者のもので、単元が紐づいていることを確かめます。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//   - unitID: 単元の識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrTaskNotFound: タスクが無い
	//   - ErrUnitNotFound: 単元が紐づいていない
	VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error
	// FindTask は、利用者のタスクの情報を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - TaskRef: タスクの情報
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrTaskNotFound: タスクが無い
	FindTask(ctx context.Context, taskID, userID uint) (TaskRef, error)
	// FindTaskUnitIDs は、タスクに紐づく単元の識別子の集合を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//
	// 戻り値:
	//   - valueobject.UnitIDSet: 単元の識別子の集合
	//   - error: 失敗の内容
	FindTaskUnitIDs(ctx context.Context, taskID uint) (valueobject.UnitIDSet, error)
}

// QuestionDirectory は、学習内容の問題への参照です。
type QuestionDirectory interface {
	// FindUnitQuestions は、単元の問題を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitID: 単元の識別子
	//
	// 戻り値:
	//   - []QuestionRef: 問題の一覧
	//   - error: 失敗の内容
	FindUnitQuestions(ctx context.Context, unitID uint) ([]QuestionRef, error)
	// FindQuestionForAnswer は、解答の登録の対象を確認して返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitID: 単元の識別子
	//   - questionID: 問題の識別子
	//   - questionChoiceID: 選択肢の識別子
	//
	// 戻り値:
	//   - AnswerTargetRef: 解答の対象
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrInvalidQuestion: 問題が対象外
	//   - ErrInvalidQuestionChoice: 選択肢が対象外
	FindQuestionForAnswer(
		ctx context.Context, unitID, questionID, questionChoiceID uint,
	) (AnswerTargetRef, error)
	// FindQuestionForAnswerUpdate は、解答の更新の対象を確認して返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - questionID: 問題の識別子
	//   - questionChoiceID: 選択肢の識別子
	//
	// 戻り値:
	//   - AnswerUpdateTargetRef: 解答の対象
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrInvalidQuestion: 問題が対象外
	//   - ErrInvalidQuestionChoice: 選択肢が対象外
	FindQuestionForAnswerUpdate(
		ctx context.Context, questionID, questionChoiceID uint,
	) (AnswerUpdateTargetRef, error)
	// FindChoiceNumbers は、選択肢の識別子ごとの番号を返します。
	//
	// 概要:
	// 論理削除した選択肢も含みます。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - questionChoiceIDs: 選択肢の識別子の一覧
	//
	// 戻り値:
	//   - map[uint]*int: 識別子ごとの番号。番号の無い選択肢の値は nil
	//   - error: 失敗の内容
	FindChoiceNumbers(ctx context.Context, questionChoiceIDs []uint) (map[uint]*int, error)
}

// UnitQuestionCountDirectory は、学習内容の問題数への参照です。
type UnitQuestionCountDirectory interface {
	// CountQuestions は、unitIDs の単元に属する問題の件数を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - unitIDs: 単元の識別子の一覧
	//
	// 戻り値:
	//   - int: 問題の件数
	//   - error: 失敗の内容
	CountQuestions(ctx context.Context, unitIDs valueobject.UnitIDSet) (int, error)
}

// TaskStatusUpdater は、タスクの状態の更新への参照です。
type TaskStatusUpdater interface {
	// UpdateTaskStatus は、タスクの状態を progress にします。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - taskID: タスクの識別子
	//   - progress: タスクの状態
	//
	// 戻り値:
	//   - error: 失敗の内容
	UpdateTaskStatus(ctx context.Context, taskID uint, progress valueobject.TaskProgress) error
}

// GoalStatusReevaluator は、目標の状態の再評価への参照です。
type GoalStatusReevaluator interface {
	// ReevaluateGoalStatus は、目標の状態を再評価します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - goalID: 目標の識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrGoalNotFound: 目標が無い
	ReevaluateGoalStatus(ctx context.Context, goalID uint) error
}
