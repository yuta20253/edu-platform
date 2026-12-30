// Package entity は、question-answering Context のエンティティを定義します。
package entity

import (
	"errors"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

var (
	errUserIDRequired   = errors.New("利用者が指定されていません")
	errCourseIDRequired = errors.New("コースが指定されていません")
)

// QuestionHistory は、1つの問題への解答の履歴です。
type QuestionHistory struct {
	id                uint
	userID            uint
	taskID            uint
	courseID          uint
	unitID            uint
	questionID        uint
	questionChoiceID  uint
	answerText        *string
	timeSpentSec      valueobject.TimeSpentSec
	isCorrect         bool // 判定の結果のうち、保存するのは正誤だけ
	explanationViewed bool
	answeredAt        valueobject.AnsweredAt
}

// NewQuestionHistory は、新しく登録する解答の履歴を返します。識別子は0にできません。
func NewQuestionHistory(
	userID, taskID, courseID, unitID, questionID, questionChoiceID uint,
	answerText *string,
	timeSpentSec valueobject.TimeSpentSec,
	judgement valueobject.Judgement,
	explanationViewed bool,
	answeredAt valueobject.AnsweredAt,
) (*QuestionHistory, error) {
	required := []struct {
		id  uint
		err error
	}{
		{userID, errUserIDRequired},
		{taskID, domain.ErrTaskIDRequired},
		{courseID, errCourseIDRequired},
		{unitID, domain.ErrUnitIDRequired},
		{questionID, domain.ErrQuestionIDRequired},
		{questionChoiceID, domain.ErrQuestionChoiceIDRequired},
	}
	for _, r := range required {
		if r.id == 0 {
			return nil, r.err
		}
	}

	return ReconstructQuestionHistory(
		0, userID, taskID, courseID, unitID, questionID, questionChoiceID, answerText,
		timeSpentSec, judgement.IsCorrect(), explanationViewed, answeredAt,
	), nil
}

// ReconstructQuestionHistory は、保存されている値から解答の履歴を組み立てます。値は検証しません。
func ReconstructQuestionHistory(
	id, userID, taskID, courseID, unitID, questionID, questionChoiceID uint,
	answerText *string,
	timeSpentSec valueobject.TimeSpentSec,
	isCorrect, explanationViewed bool,
	answeredAt valueobject.AnsweredAt,
) *QuestionHistory {
	return &QuestionHistory{
		id: id, userID: userID, taskID: taskID, courseID: courseID, unitID: unitID,
		questionID: questionID, questionChoiceID: questionChoiceID, answerText: answerText,
		timeSpentSec: timeSpentSec, isCorrect: isCorrect,
		explanationViewed: explanationViewed, answeredAt: answeredAt,
	}
}

// Reanswer は、解答の内容と判定の結果、解答日時を差し替えます。
func (h *QuestionHistory) Reanswer(
	questionChoiceID uint,
	answerText *string,
	timeSpentSec valueobject.TimeSpentSec,
	judgement valueobject.Judgement,
	explanationViewed bool,
	answeredAt valueobject.AnsweredAt,
) error {
	if questionChoiceID == 0 {
		return domain.ErrQuestionChoiceIDRequired
	}

	h.questionChoiceID = questionChoiceID
	h.answerText = answerText
	h.timeSpentSec = timeSpentSec
	h.isCorrect = judgement.IsCorrect()
	h.explanationViewed = explanationViewed
	h.answeredAt = answeredAt

	return nil
}

// ID は、識別子を返します。保存する前は0です。
func (h QuestionHistory) ID() uint { return h.id }

// UserID は、解答した利用者の識別子を返します。
func (h QuestionHistory) UserID() uint { return h.userID }

// TaskID は、タスクの識別子を返します。
func (h QuestionHistory) TaskID() uint { return h.taskID }

// CourseID は、コースの識別子を返します。
func (h QuestionHistory) CourseID() uint { return h.courseID }

// UnitID は、単元の識別子を返します。
func (h QuestionHistory) UnitID() uint { return h.unitID }

// QuestionID は、問題の識別子を返します。
func (h QuestionHistory) QuestionID() uint { return h.questionID }

// QuestionChoiceID は、選択した選択肢の識別子を返します。
func (h QuestionHistory) QuestionChoiceID() uint { return h.questionChoiceID }

// AnswerText は、テキストの解答を返します。無ければ nil です。
func (h QuestionHistory) AnswerText() *string { return h.answerText }

// TimeSpentSec は、解答にかかった時間を返します。
func (h QuestionHistory) TimeSpentSec() valueobject.TimeSpentSec { return h.timeSpentSec }

// IsCorrect は、正解かを返します。
func (h QuestionHistory) IsCorrect() bool { return h.isCorrect }

// ExplanationViewed は、解説を閲覧したかを返します。
func (h QuestionHistory) ExplanationViewed() bool { return h.explanationViewed }

// AnsweredAt は、解答日時を返します。
func (h QuestionHistory) AnsweredAt() valueobject.AnsweredAt { return h.answeredAt }
