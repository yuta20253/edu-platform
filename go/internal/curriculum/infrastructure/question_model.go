package infrastructure

import "time"

// QuestionRow は questions テーブルの行です。子の行は Preload したときだけ入ります。
type QuestionRow struct {
	ID            uint
	UnitID        uint
	QuestionText  string
	CorrectAnswer string
	DeletedAt     *time.Time
	Choices       []QuestionChoiceRow      `gorm:"foreignKey:QuestionID"`
	Hints         []QuestionHintRow        `gorm:"foreignKey:QuestionID"`
	Explanations  []QuestionExplanationRow `gorm:"foreignKey:QuestionID"`
}

// TableName は対応するテーブル名を返します。
func (QuestionRow) TableName() string { return "questions" }

// QuestionChoiceRow は question_choices テーブルの行です。
type QuestionChoiceRow struct {
	ID           uint
	QuestionID   uint
	ChoiceNumber *int
	ChoiceText   *string
	DeletedAt    *time.Time
}

// TableName は対応するテーブル名を返します。
func (QuestionChoiceRow) TableName() string { return "question_choices" }

// QuestionHintRow は question_hints テーブルの行です。
type QuestionHintRow struct {
	ID         uint
	QuestionID uint
	StepNumber *int
	HintText   *string
	DeletedAt  *time.Time
}

// TableName は対応するテーブル名を返します。
func (QuestionHintRow) TableName() string { return "question_hints" }

// QuestionExplanationRow は question_explanations テーブルの行です。
type QuestionExplanationRow struct {
	ID              uint
	QuestionID      uint
	ExplanationType *string
	ExplanationText *string
	DeletedAt       *time.Time
}

// TableName は対応するテーブル名を返します。
func (QuestionExplanationRow) TableName() string { return "question_explanations" }

// AnswerTargetRow は、単元に属する問題の、コースの識別子と正解です。
type AnswerTargetRow struct {
	CourseID      uint
	CorrectAnswer string
}

// CourseSubjectRow は、コースと所属する教科を結合した行です。
type CourseSubjectRow struct {
	CourseID    uint
	SubjectID   uint
	SubjectName string
}

// QuestionLocationRow は、問題と所属する単元・コースを結合した行です。
type QuestionLocationRow struct {
	QuestionID   uint
	QuestionText string
	UnitID       uint
	UnitName     string
	CourseID     uint
}
