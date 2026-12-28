// Package gormrepo は、question-answering Context の永続化を GORM で実装します。
package gormrepo

import "time"

// questionHistoryModel は、question_histories の行です。
// 論理削除した行も参照するため、DeletedAt は gorm.DeletedAt にしません。
type questionHistoryModel struct {
	ID                uint
	UserID            uint
	TaskID            uint
	CourseID          uint
	UnitID            uint
	QuestionID        uint
	QuestionChoiceID  uint
	AnswerText        *string
	TimeSpentSec      *int
	IsCorrect         bool
	ExplanationViewed bool
	AnsweredAt        time.Time
	DeletedAt         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// TableName は question_histories テーブルを指します。
func (questionHistoryModel) TableName() string { return "question_histories" }
