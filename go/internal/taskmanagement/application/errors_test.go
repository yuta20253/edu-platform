package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestErrorMessages(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{application.ErrTitleRequired, "タイトルを入力してください"},
		{application.ErrTitleTooLong, "タイトルは100文字以内で入力してください"},
		{application.ErrContentRequired, "内容を入力してください"},
		{application.ErrDueDateRequired, "期限を入力してください"},
		{application.ErrInvalidDueDate, "期限は正しい日付を入力してください"},
		{application.ErrPriorityRequired, "優先度を入力してください"},
		{application.ErrGoalRequired, "目標を入力してください"},
		{application.ErrGoalNotOwned, "目標が不正です"},
		{application.ErrDueDateAfterGoalDueDate, "期限は目標の期限以前にしてください"},
		{application.ErrUnitNotFound, "単元に不正な値が含まれています"},
		{application.ErrStartedUnitCannotBeRemoved, "単元のうち学習開始済みのものは削除できません"},
		{application.ErrTaskNotFound, "タスクが見つかりません"},
	}

	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}
