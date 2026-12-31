// Package application は、task-management Context のモデルと永続化、公開操作を提供します。
package application

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

// maxTitleLength は、タイトルの文字数の上限です。tasks.title の長さと同じです。
const maxTitleLength = 100

// Task は、生徒のタスクです。
type Task struct {
	ID     uint
	UserID uint
	// GoalID は目標の識別子です。列が NULL の場合は0です。
	GoalID   uint
	Title    string
	Content  string
	Priority Priority
	DueDate  DueDate
	// EstimatedTime は見積時間です。列が NULL の行があります。
	EstimatedTime *int
	// Status は ApplyStatus で変更します。
	Status      TaskStatus
	Memo        *string
	CompletedAt *time.Time
	DeletedAt   gorm.DeletedAt
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Validate は、タスクの項目を検証します。
//
// 概要:
// 失敗はすべて errors.Join でまとめて返します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTitleRequired: タイトルが空か空白のみ
//   - ErrTitleTooLong: タイトルが長すぎる
//   - ErrContentRequired: 内容が空か空白のみ
//   - ErrDueDateRequired: 期限日が未設定
//   - ErrPriorityRequired: 優先度が許容値の範囲外
//   - ErrInvalidTaskStatus: 状態が許容値の範囲外
func (t *Task) Validate() error {
	var errs []error
	if strings.TrimSpace(t.Title) == "" {
		errs = append(errs, ErrTitleRequired)
	}
	if utf8.RuneCountInString(t.Title) > maxTitleLength {
		errs = append(errs, ErrTitleTooLong)
	}
	if strings.TrimSpace(t.Content) == "" {
		errs = append(errs, ErrContentRequired)
	}
	if t.DueDate.IsZero() {
		errs = append(errs, ErrDueDateRequired)
	}
	if !t.Priority.IsValid() {
		errs = append(errs, ErrPriorityRequired)
	}
	if !t.Status.IsValid() {
		errs = append(errs, ErrInvalidTaskStatus)
	}

	return errors.Join(errs...)
}

// ApplyStatus は、状態を反映し、完了日時を合わせます。
//
// 概要:
// 完了なら現在時刻、それ以外は nil です。
//
// 引数:
//   - s: 反映する状態
func (t *Task) ApplyStatus(s TaskStatus) {
	t.Status = s
	t.CompletedAt = nil
	if s == TaskStatusCompleted {
		now := time.Now().UTC()
		t.CompletedAt = &now
	}
}

// IsNotStarted は、未着手かを返します。
//
// 戻り値:
//   - bool: 未着手なら真
func (t Task) IsNotStarted() bool {
	return t.Status == TaskStatusNotStarted
}
