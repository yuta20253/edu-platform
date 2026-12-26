package application

// UnitInfo は、単元の情報です。
type UnitInfo struct {
	ID                uint
	CourseID          uint
	UnitName          string
	CourseLevelNumber int
	CourseLevelName   string
}

// QuestionInfo は、問題の情報です。
type QuestionInfo struct {
	ID            uint
	UnitID        uint
	CourseID      uint
	QuestionText  string
	CorrectAnswer string
	Choices       []QuestionChoiceInfo
	Hints         []QuestionHintInfo
}

// QuestionChoiceInfo は、問題の選択肢です。
type QuestionChoiceInfo struct {
	ID           uint
	QuestionID   uint
	ChoiceNumber *int
	ChoiceText   *string
}

// QuestionHintInfo は、問題のヒントです。
type QuestionHintInfo struct {
	ID         uint
	QuestionID uint
	StepNumber *int
	HintText   *string
}

// AnswerTargetInfo は、解答の登録の判定に使う値です。
// 選択肢に番号が無い場合、SelectedChoiceNumber は 0 です。
type AnswerTargetInfo struct {
	CourseID             uint
	SelectedChoiceNumber int
	CorrectAnswer        string
}

// AnswerUpdateTargetInfo は、解答の更新の判定に使う値です。
// 選択肢に番号が無い場合、SelectedChoiceNumber は 0 です。
type AnswerUpdateTargetInfo struct {
	SelectedChoiceNumber int
	CorrectAnswer        string
}

// CourseSubjectInfo は、コースが所属する教科です。
type CourseSubjectInfo struct {
	CourseID    uint
	SubjectID   uint
	SubjectName string
}
