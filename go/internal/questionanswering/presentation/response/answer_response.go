package response

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"

// AnswerResponse は、解答の登録・更新のレスポンスです。
type AnswerResponse struct {
	SelectedAnswer int  `json:"selected_answer"`
	CorrectAnswer  int  `json:"correct_answer"`
	IsCorrect      bool `json:"is_correct"`
}

// NewAnswerResponse は、判定の結果をレスポンスにします。
func NewAnswerResponse(r dto.AnswerResult) AnswerResponse {
	return AnswerResponse{
		SelectedAnswer: r.SelectedAnswer,
		CorrectAnswer:  r.CorrectAnswer,
		IsCorrect:      r.IsCorrect,
	}
}
