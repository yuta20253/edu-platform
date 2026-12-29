package service_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestTaskCompletionPolicy_Decide(t *testing.T) {
	tests := []struct {
		name             string
		alreadyCompleted bool
		answered, total  int
		want             valueobject.TaskProgress
	}{
		{name: "完了済みで未解答", alreadyCompleted: true, answered: 0, total: 3,
			want: valueobject.TaskProgressCompleted},
		{name: "完了済みで途中", alreadyCompleted: true, answered: 1, total: 3,
			want: valueobject.TaskProgressCompleted},
		{name: "件数が一致", answered: 3, total: 3, want: valueobject.TaskProgressCompleted},
		{name: "1件以上で届かない", answered: 1, total: 3, want: valueobject.TaskProgressInProgress},
		{name: "未解答", answered: 0, total: 1, want: valueobject.TaskProgressNotStarted},
		{name: "対象の問題が0件", answered: 0, total: 0, want: valueobject.TaskProgressCompleted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.NewTaskCompletionPolicy().
				Decide(tt.alreadyCompleted, tt.answered, tt.total)
			if got != tt.want {
				t.Errorf("Decide() = %v, want %v", got, tt.want)
			}
		})
	}
}
