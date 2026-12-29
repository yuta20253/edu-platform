// Package gormrepo は、question-answering Context の永続化を GORM で実装します。
package gormrepo

import (
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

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

func toQuestionHistoryModel(h *entity.QuestionHistory) questionHistoryModel {
	return questionHistoryModel{
		ID: h.ID(), UserID: h.UserID(), TaskID: h.TaskID(), CourseID: h.CourseID(),
		UnitID: h.UnitID(), QuestionID: h.QuestionID(), QuestionChoiceID: h.QuestionChoiceID(),
		AnswerText: h.AnswerText(), TimeSpentSec: h.TimeSpentSec().Value(),
		IsCorrect: h.IsCorrect(), ExplanationViewed: h.ExplanationViewed(),
		AnsweredAt: h.AnsweredAt().Value(),
	}
}

func (m questionHistoryModel) toEntity() (*entity.QuestionHistory, error) {
	spent, err := valueobject.NewTimeSpentSec(m.TimeSpentSec)
	if err != nil {
		return nil, fmt.Errorf("解答履歴(id=%d)の解答時間が不正です: %w", m.ID, err)
	}
	answeredAt, err := valueobject.NewAnsweredAt(m.AnsweredAt)
	if err != nil {
		return nil, fmt.Errorf("解答履歴(id=%d)の解答日時が不正です: %w", m.ID, err)
	}

	return entity.ReconstructQuestionHistory(
		m.ID, m.UserID, m.TaskID, m.CourseID, m.UnitID, m.QuestionID, m.QuestionChoiceID,
		m.AnswerText, spent, m.IsCorrect, m.ExplanationViewed, answeredAt,
	), nil
}

func toEntities(models []questionHistoryModel) ([]*entity.QuestionHistory, error) {
	histories := make([]*entity.QuestionHistory, 0, len(models))
	for _, m := range models {
		h, err := m.toEntity()
		if err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}

	return histories, nil
}
