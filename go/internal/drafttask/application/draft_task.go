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

// Validate は、項目を検証します。失敗はすべてまとめて返します。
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
