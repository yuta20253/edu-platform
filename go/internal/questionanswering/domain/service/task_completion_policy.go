package service

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"

// TaskCompletionPolicy は、解答の状況からタスクのあるべき状態を判定します。
type TaskCompletionPolicy struct{}

// NewTaskCompletionPolicy は TaskCompletionPolicy を返します。
func NewTaskCompletionPolicy() *TaskCompletionPolicy { return &TaskCompletionPolicy{} }

// Decide は、タスクのあるべき状態を返します。完了済みのタスクは完了のままです。
// 対象の問題が0件の場合は、解答済みの件数と一致するため完了です。
func (p *TaskCompletionPolicy) Decide(
	alreadyCompleted bool, answeredCount, totalQuestionCount int,
) valueobject.TaskProgress {
	switch {
	case alreadyCompleted || answeredCount == totalQuestionCount:
		return valueobject.TaskProgressCompleted
	case answeredCount >= 1:
		return valueobject.TaskProgressInProgress
	default:
		return valueobject.TaskProgressNotStarted
	}
}
