// Package repository は、question-answering Context の永続化のインターフェースを定義します。
package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// QuestionHistoryRepository は、解答履歴を扱います。
type QuestionHistoryRepository interface {
	// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子の集合を返します。
	// 論理削除した解答履歴も含みます。
	FindStartedUnitIDs(
		ctx context.Context, userID, taskID uint,
	) (valueobject.UnitIDSet, error)
}
