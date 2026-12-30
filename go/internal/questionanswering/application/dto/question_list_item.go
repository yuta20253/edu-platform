package dto

// QuestionListItem は、問題の一覧の1件です。解答の前に返すため、正解は持ちません。
type QuestionListItem struct {
	ID           uint
	UnitID       uint
	CourseID     uint
	QuestionText string
	Answered     bool
	Hints        []QuestionHintItem
	Choices      []QuestionChoiceItem
}

// QuestionHintItem は、問題のヒントです。
type QuestionHintItem struct {
	ID         uint
	QuestionID uint
	StepNumber *int
	HintText   *string
}

// QuestionChoiceItem は、問題の選択肢です。
type QuestionChoiceItem struct {
	ID           uint
	QuestionID   uint
	ChoiceNumber *int
	ChoiceText   *string
}
