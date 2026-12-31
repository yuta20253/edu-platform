// Package response は、question-answering Context のHTTPのレスポンスの型を定義します。
package response

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"

// QuestionResponse は、問題の一覧の1件です。
type QuestionResponse struct {
	ID              uint                     `json:"id"`
	UnitID          uint                     `json:"unit_id"`
	QuestionText    string                   `json:"question_text"`
	CourseID        uint                     `json:"course_id"`
	Answered        bool                     `json:"answered"`
	QuestionHints   []QuestionHintResponse   `json:"question_hints"`
	QuestionChoices []QuestionChoiceResponse `json:"question_choices"`
}

// QuestionHintResponse は、問題のヒントです。
type QuestionHintResponse struct {
	ID         uint    `json:"id"`
	QuestionID uint    `json:"question_id"`
	StepNumber *int    `json:"step_number"`
	HintText   *string `json:"hint_text"`
}

// QuestionChoiceResponse は、問題の選択肢です。
type QuestionChoiceResponse struct {
	ID           uint    `json:"id"`
	QuestionID   uint    `json:"question_id"`
	ChoiceNumber *int    `json:"choice_number"`
	ChoiceText   *string `json:"choice_text"`
}

// NewQuestionListResponse は、問題の一覧のレスポンスを返します。0件の場合は空の配列です。
func NewQuestionListResponse(questionItems []dto.QuestionListItem) []QuestionResponse {
	responses := make([]QuestionResponse, 0, len(questionItems))
	for _, item := range questionItems {
		hints := make([]QuestionHintResponse, 0, len(item.Hints))
		for _, h := range item.Hints {
			hints = append(hints, QuestionHintResponse(h))
		}
		choices := make([]QuestionChoiceResponse, 0, len(item.Choices))
		for _, c := range item.Choices {
			choices = append(choices, QuestionChoiceResponse(c))
		}
		responses = append(responses, QuestionResponse{
			ID: item.ID, UnitID: item.UnitID, QuestionText: item.QuestionText,
			CourseID: item.CourseID, Answered: item.Answered,
			QuestionHints: hints, QuestionChoices: choices,
		})
	}

	return responses
}
