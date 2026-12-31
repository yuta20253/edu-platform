// Package request は、question-answering Context のHTTPのリクエストの型です。
package request

// AnswerRequest は、解答の登録・更新のリクエストボディです。
// 必須と範囲の検証は行いません。
type AnswerRequest struct {
	QuestionID        uint    `json:"question_id"`
	QuestionChoiceID  uint    `json:"question_choice_id"`
	AnswerText        *string `json:"answer_text"`
	TimeSpentSec      *int    `json:"time_spent_sec"`
	ExplanationViewed *bool   `json:"explanation_viewed"`
}
