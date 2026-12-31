package response

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"

// ConfirmationResponse は、解答確認の1問分です。
type ConfirmationResponse struct {
	QuestionID           uint    `json:"question_id"`
	QuestionText         string  `json:"question_text"`
	CorrectAnswer        *string `json:"correct_answer"`
	IsCorrect            *bool   `json:"is_correct"`
	SelectedChoiceNumber *int    `json:"selected_choice_number"`
	Status               string  `json:"status"`
	TimeSpentSec         *int    `json:"time_spent_sec"`
}

// NewConfirmationResponse は、解答確認のレスポンスを返します。0件の場合は空の配列です。
func NewConfirmationResponse(confirmationItems []dto.ConfirmationItem) []ConfirmationResponse {
	responses := make([]ConfirmationResponse, 0, len(confirmationItems))
	for _, item := range confirmationItems {
		responses = append(responses, ConfirmationResponse(item))
	}

	return responses
}
