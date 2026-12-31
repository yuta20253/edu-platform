package dto

// CreateAnswerCommand は、解答の登録の入力です。
type CreateAnswerCommand struct {
	UserID           uint
	TaskID           uint
	UnitID           uint
	QuestionID       uint
	QuestionChoiceID uint
	// AnswerText と TimeSpentSec は任意で、未指定は nil です。
	AnswerText        *string
	TimeSpentSec      *int
	ExplanationViewed bool
}
