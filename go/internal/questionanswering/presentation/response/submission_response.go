package response

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"

// SubmissionResponse は、提出のレスポンスです。
type SubmissionResponse struct {
	Status string `json:"status"`
}

// NewSubmissionResponse は、提出の結果をレスポンスにします。
func NewSubmissionResponse(r dto.SubmissionResult) SubmissionResponse {
	return SubmissionResponse{Status: r.Status}
}
