// Package response は、study-log Context のレスポンスの型を定義します。
package response

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

// dateTimeLayout は、レスポンスの日時の書式です。
const dateTimeLayout = "2006-01-02T15:04:05.000-07:00"

// japanStandardTime は、レスポンスの日時のタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// CreateStudyLogResponse は、作成した学習ログの識別子です。
type CreateStudyLogResponse struct {
	StudyLogID uint `json:"study_log_id"`
}

// StudyLogResponse は、学習ログです。
type StudyLogResponse struct {
	ID              uint    `json:"id"`
	Status          string  `json:"status"`
	StartedAt       string  `json:"started_at"`
	EndedAt         *string `json:"ended_at"`
	DurationMinutes *int    `json:"duration_minutes"`
}

// NewStudyLogResponse は、学習ログをレスポンスの型にします。
//
// 概要:
// 日時は日本時間で、秒の小数3桁までにします。
//
// 引数:
//   - log: 学習ログ
//
// 戻り値:
//   - StudyLogResponse: レスポンス
func NewStudyLogResponse(log *application.StudyLog) StudyLogResponse {
	var endedAt *string
	if log.EndedAt != nil {
		formatted := formatDateTime(*log.EndedAt)
		endedAt = &formatted
	}

	return StudyLogResponse{
		ID:              log.ID,
		Status:          log.Status.String(),
		StartedAt:       formatDateTime(log.StartedAt),
		EndedAt:         endedAt,
		DurationMinutes: log.DurationMinutes,
	}
}

// formatDateTime は、日時をレスポンスの書式にします。
//
// 引数:
//   - t: 日時
//
// 戻り値:
//   - string: 日本時間の日時
func formatDateTime(t time.Time) string {
	return t.In(japanStandardTime).Format(dateTimeLayout)
}
