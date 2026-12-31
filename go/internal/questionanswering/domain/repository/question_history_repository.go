// Package repository は、question-answering Context の永続化のインターフェースを定義します。
package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// QuestionHistoryRepository は、解答履歴を扱います。
// CountAnsweredByTask を除き、論理削除した解答履歴も対象にします。
type QuestionHistoryRepository interface {
	// Create は、解答履歴を保存します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - h: 解答履歴
	//
	// 戻り値:
	//   - error: 失敗の内容
	Create(ctx context.Context, h *entity.QuestionHistory) error
	// Update は、解答の内容と判定の結果、解答日時を更新します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - h: 解答履歴
	//
	// 戻り値:
	//   - error: 失敗の内容
	Update(ctx context.Context, h *entity.QuestionHistory) error
	// FindByAnswerKey は、4つの条件に一致する解答履歴を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - taskID: タスクの識別子
	//   - unitID: 単元の識別子
	//   - questionID: 問題の識別子
	//
	// 戻り値:
	//   - *entity.QuestionHistory: 解答履歴
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrQuestionHistoryNotFound: 該当する解答履歴が無い
	FindByAnswerKey(
		ctx context.Context, userID, taskID, unitID, questionID uint,
	) (*entity.QuestionHistory, error)
	// FindAnsweredQuestionIDs は、タスクの単元で解答した問題の識別子の集合を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - taskID: タスクの識別子
	//   - unitID: 単元の識別子
	//
	// 戻り値:
	//   - valueobject.QuestionIDSet: 問題の識別子の集合
	//   - error: 失敗の内容
	FindAnsweredQuestionIDs(
		ctx context.Context, userID, taskID, unitID uint,
	) (valueobject.QuestionIDSet, error)
	// FindByQuestionIDs は、指定の問題の解答履歴を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - taskID: タスクの識別子
	//   - unitID: 単元の識別子
	//   - questionIDs: 問題の識別子の集合
	//
	// 戻り値:
	//   - []*entity.QuestionHistory: 解答履歴の一覧
	//   - error: 失敗の内容
	FindByQuestionIDs(
		ctx context.Context, userID, taskID, unitID uint, questionIDs valueobject.QuestionIDSet,
	) ([]*entity.QuestionHistory, error)
	// CountAnsweredByTask は、タスクの解答済みの件数を返します。
	//
	// 概要:
	// 論理削除した解答履歴と、論理削除した問題への解答は数えません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - taskID: タスクの識別子
	//
	// 戻り値:
	//   - int: 解答済みの件数
	//   - error: 失敗の内容
	CountAnsweredByTask(ctx context.Context, userID, taskID uint) (int, error)
	// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子の集合を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//   - taskID: タスクの識別子
	//
	// 戻り値:
	//   - valueobject.UnitIDSet: 単元の識別子の集合
	//   - error: 失敗の内容
	FindStartedUnitIDs(
		ctx context.Context, userID, taskID uint,
	) (valueobject.UnitIDSet, error)
}
