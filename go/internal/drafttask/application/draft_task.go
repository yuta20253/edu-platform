package application

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// maxTitleLength は、タイトルの文字数の上限です。draft_tasks.title の長さと同じです。
	maxTitleLength = 100
	// maxTextLength は、内容とメモの文字数の上限です。
	maxTextLength = 10000
)

// DraftTask は、生徒の下書きタスクです。
type DraftTask struct {
	ID     uint
	UserID uint
	// GoalID は目標の識別子です。列が NULL の行があります。
	GoalID   *uint
	Title    string
	Content  string
	Priority DraftTaskPriority
	DueDate  DueDate
	// EstimatedTime は見積時間です。列が NULL の行があります。
	EstimatedTime *int
	Status        DraftTaskStatus
	Memo          *string
	CompletedAt   *time.Time
	// DeletedAt は gorm.DeletedAt にしません。論理削除済みの行も取得の対象にするためです。
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate は、下書きタスクの項目を検証します。
//
// 概要:
// 失敗はすべて errors.Join でまとめて返します。
//
// 戻り値:
//   - error: まとめた検証の失敗。すべて通れば nil
//
// エラー:
//   - ErrTitleRequired: タイトルが空か空白のみ
//   - ErrTitleTooLong: タイトルが100文字を超える
//   - ErrContentRequired: 内容が空か空白のみ
//   - ErrContentTooLong: 内容が10000文字を超える
//   - ErrInvalidPriority: 優先度が許容値の範囲外
//   - ErrDueDateRequired: 期限日が未設定
//   - ErrMemoTooLong: メモが10000文字を超える
//   - ErrInvalidDraftTaskStatus: 状態が許容値の範囲外
func (d *DraftTask) Validate() error {
	var errs []error
	if strings.TrimSpace(d.Title) == "" {
		errs = append(errs, ErrTitleRequired)
	}
	if utf8.RuneCountInString(d.Title) > maxTitleLength {
		errs = append(errs, ErrTitleTooLong)
	}
	if strings.TrimSpace(d.Content) == "" {
		errs = append(errs, ErrContentRequired)
	}
	if utf8.RuneCountInString(d.Content) > maxTextLength {
		errs = append(errs, ErrContentTooLong)
	}
	if !d.Priority.IsValid() {
		errs = append(errs, ErrInvalidPriority)
	}
	if d.DueDate.IsZero() {
		errs = append(errs, ErrDueDateRequired)
	}
	if d.Memo != nil && utf8.RuneCountInString(*d.Memo) > maxTextLength {
		errs = append(errs, ErrMemoTooLong)
	}
	if !d.Status.IsValid() {
		errs = append(errs, ErrInvalidDraftTaskStatus)
	}

	return errors.Join(errs...)
}
