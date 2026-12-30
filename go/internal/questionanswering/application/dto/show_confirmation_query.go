package dto

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"

// ShowConfirmationQuery は、解答確認の取得の条件です。
type ShowConfirmationQuery struct {
	UserID uint
	TaskID uint
	UnitID uint
	// AnsweredQuestionIDs は、解答済みとして指定された問題です。解答履歴はこの問題だけを調べます。
	AnsweredQuestionIDs valueobject.QuestionIDSet
}
