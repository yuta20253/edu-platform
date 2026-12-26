package application

import "time"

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

// SearchCoursesParams は、コースの検索の条件です。
type SearchCoursesParams struct {
	SubjectID *uint
	Keyword   string
	Sort      string // level_name / created_at / id
	Order     string // asc / desc
	Page      int
	PerPage   int
}

// CourseSummary は、コースの一覧の1件です。
// 科目の無いコースは、SubjectID が 0、SubjectName が空文字です。
type CourseSummary struct {
	ID             uint
	SubjectID      uint
	SubjectName    string
	LevelNumber    int
	LevelName      string
	UnitsCount     int
	QuestionsCount int
	CreatedAt      time.Time
}

// CourseDetail は、コースの詳細です。
type CourseDetail struct {
	ID          uint
	SubjectID   uint
	SubjectName string
	LevelNumber int
	LevelName   string
	Description string
	Units       []UnitSummary
}

// UnitSummary は、コースの詳細に含む単元です。
type UnitSummary struct {
	ID             uint
	UnitName       string
	QuestionsCount int
}

// UnitDetail は、単元の詳細です。
type UnitDetail struct {
	ID        uint
	CourseID  uint
	UnitName  string
	Course    CourseRef
	Questions []QuestionDetail
}

// CourseRef は、単元が属するコースです。
type CourseRef struct {
	ID          uint
	SubjectID   uint
	SubjectName string
	LevelName   string
	LevelNumber int
}

// QuestionDetail は、単元の詳細に含む問題です。
type QuestionDetail struct {
	ID            uint
	QuestionText  string
	CorrectAnswer string
	Choices       []ChoiceDetail
	Hints         []HintDetail
	Explanations  []ExplanationDetail
}

// ChoiceDetail は、問題の詳細に含む選択肢です。
type ChoiceDetail struct {
	ID           uint
	ChoiceNumber int
	Text         string
}

// HintDetail は、問題の詳細に含むヒントです。
type HintDetail struct {
	ID         uint
	StepNumber int
	Text       string
}

// ExplanationDetail は、問題の詳細に含む解説です。
type ExplanationDetail struct {
	ID   uint
	Text string
}

// QuestionLocationInfo は、問題と所属する単元・コースの対応です。
type QuestionLocationInfo struct {
	QuestionID   uint
	QuestionText string
	UnitID       uint
	UnitName     string
	CourseID     uint
}

// SubjectCurriculumIDs は、教科に属するコースと単元の識別子です。
type SubjectCurriculumIDs struct {
	CourseIDs []uint
	UnitIDs   []uint
}

// ContentInventory は、学習内容の在庫です。
type ContentInventory struct {
	TotalUnits           int
	UnitIDsWithQuestions []uint
}
