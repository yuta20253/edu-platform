package dto

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"

// ShowConfirmationQuery は、解答確認の取得の条件です。
type ShowConfirmationQuery struct {
	UserID uint
	TaskID uint
	UnitID uint
	// AnsweredQuestionIDs は、解答済みとして指定された問題です。解答履歴はこの問題だけを調べます。
	AnsweredQuestionIDs valueobject.QuestionIDSet
	// InputError は、呼び出し元が見つけた入力の不備です。
	// 対象の確認を先にするため、確認の後にそのまま返します。
	InputError error
}
