// Package questionanswering は、問題の解答を扱う question-answering Context です。
// 現在は、解答した単元を他Contextへ公開する操作だけを提供します。
package questionanswering

import (
	"context"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
)

// Context は、question-answering Context の依存関係と公開操作を持ちます。
type Context struct {
	histories repository.QuestionHistoryRepository
}

// NewContext は、question-answering Context を組み立てます。
func NewContext(db *gorm.DB) *Context {
	return &Context{histories: gormrepo.NewQuestionHistoryRepository(db)}
}

// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子を昇順で返します。
// 所有者の確認は呼び出し側が行います。
func (c *Context) FindStartedUnitIDs(
	ctx context.Context, userID, taskID uint,
) ([]uint, error) {
	ids, err := c.histories.FindStartedUnitIDs(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	return ids.Slice(), nil
}
