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
	Create(ctx context.Context, h *entity.QuestionHistory) error
	// Update は、解答の内容と判定の結果、解答日時を更新します。
	Update(ctx context.Context, h *entity.QuestionHistory) error
	// FindByAnswerKey は、4つの条件に一致する解答履歴を返します。
	// 無い場合は domain.ErrQuestionHistoryNotFound です。
	FindByAnswerKey(
		ctx context.Context, userID, taskID, unitID, questionID uint,
	) (*entity.QuestionHistory, error)
	// FindAnsweredQuestionIDs は、タスクの単元で解答した問題の識別子の集合を返します。
	FindAnsweredQuestionIDs(
		ctx context.Context, userID, taskID, unitID uint,
	) (valueobject.QuestionIDSet, error)
	// FindByQuestionIDs は、指定の問題の解答履歴を返します。
	FindByQuestionIDs(
		ctx context.Context, userID, taskID, unitID uint, questionIDs valueobject.QuestionIDSet,
	) ([]*entity.QuestionHistory, error)
	// CountAnsweredByTask は、タスクの解答済みの件数を返します。
	// 論理削除した解答履歴と、論理削除した問題への解答は数えません。
	CountAnsweredByTask(ctx context.Context, userID, taskID uint) (int, error)
	// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子の集合を返します。
	FindStartedUnitIDs(
		ctx context.Context, userID, taskID uint,
	) (valueobject.UnitIDSet, error)
}
