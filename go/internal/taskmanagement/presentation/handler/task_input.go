package handler

import (
	"context"
	"errors"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
)

// taskInput は、作成と更新で共通する入力です。
type taskInput struct {
	title, content, priority, dueDate request.LooseString
	memo                              *request.LooseString
}

// apply は、入力を task に反映して検証し、検証の失敗を返します。
// 優先度と期限日を解釈できない場合は、その項目の未入力の失敗を加えません。
func (in taskInput) apply(task *application.Task) []error {
	task.Title, task.Content = valueOf(in.title), valueOf(in.content)
	task.Memo = nil
	if in.memo != nil {
		task.Memo = in.memo.Ptr()
	}

	priority, priorityErr := application.ParsePriority(valueOf(in.priority))
	dueDate, dateErr := application.NewDueDate(valueOf(in.dueDate))
	task.Priority, task.DueDate = priority, dueDate

	var failures []error
	for _, err := range []error{priorityErr, dateErr} {
		if err != nil {
			failures = append(failures, err)
		}
	}
	for _, err := range unjoin(task.Validate()) {
		if priorityErr != nil && errors.Is(err, application.ErrPriorityRequired) ||
			dateErr != nil && errors.Is(err, application.ErrDueDateRequired) {
			continue
		}
		failures = append(failures, err)
	}

	return failures
}

// checkGoalOwner は、指定の目標が利用者のものかを確かめ、目標の識別子を返します。
// 目標の指定が無い場合は、ErrGoalRequired と ErrGoalNotOwned の両方の失敗を加えます。
func (h *TaskHandler) checkGoalOwner(
	ctx context.Context, goalID *uint, userID uint, failures *[]error,
) (id uint, owned bool, err error) {
	if goalID == nil {
		*failures = append(*failures, application.ErrGoalRequired, application.ErrGoalNotOwned)

		return 0, false, nil
	}

	owned, err = h.goals.IsOwnedByUser(ctx, *goalID, userID)
	if err == nil && !owned {
		*failures = append(*failures, application.ErrGoalNotOwned)
	}

	return *goalID, owned, err
}

// checkUnits は、指定の単元が使えるかを確かめ、指定の集合を返します。
// 識別子にできない値、重複、存在しない単元がある場合は、失敗に ErrUnitNotFound を加えます。
func (h *TaskHandler) checkUnits(
	ctx context.Context, list request.LooseUintList, failures *[]error,
) (application.UnitIDSet, error) {
	ids := application.NewUnitIDSet(list.IDs())
	found := !list.Invalid() && len(ids) == len(list.IDs())
	if found {
		var err error
		if found, err = h.units.ExistsAll(ctx, ids); err != nil {
			return nil, err
		}
	}
	if !found {
		*failures = append(*failures, application.ErrUnitNotFound)
	}

	return ids, nil
}

// decideUnits は、指定の単元へ合わせるために追加する単元と外す単元を返します。
func (h *TaskHandler) decideUnits(
	ctx context.Context, taskID, userID uint, list request.LooseUintList, failures *[]error,
) (add, remove application.UnitIDSet, err error) {
	desired, err := h.checkUnits(ctx, list, failures)
	if err != nil {
		return nil, nil, err
	}
	current, err := h.linkStore.FindUnitIDsByTaskID(ctx, taskID)
	if err != nil {
		return nil, nil, err
	}
	started, err := h.startedUnits.FindStartedUnitIDsByTaskID(ctx, taskID, userID)
	if err != nil {
		return nil, nil, err
	}

	add, remove, err = h.policy.Decide(current, desired, started)
	if err != nil {
		*failures = append(*failures, err)
	}

	return add, remove, nil
}

// checkGoalDueDate は、タスクの期限日が目標の期限日より後の場合に、失敗を加えます。
// 期限日に失敗がある場合と、目標か目標の期限日が無い場合は比べません。
func (h *TaskHandler) checkGoalDueDate(
	ctx context.Context, task *application.Task, userID uint, failures *[]error,
) error {
	due := task.DueDate.Ptr()
	if due == nil {
		return nil
	}

	goalDue, found, err := h.goals.FindDueDate(ctx, task.GoalID, userID)
	if err != nil {
		return err
	}
	// 暦日で比べ、同じ日は許容する
	if found && goalDue != nil && due.Format(time.DateOnly) > goalDue.Format(time.DateOnly) {
		*failures = append(*failures, application.ErrDueDateAfterGoalDueDate)
	}

	return nil
}

func valueOf(s request.LooseString) string {
	if p := s.Ptr(); p != nil {
		return *p
	}

	return ""
}

// unjoin は、errors.Join でまとめたエラーを、個々のエラーに分けます。
func unjoin(err error) []error {
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		return joined.Unwrap()
	}

	return nil
}
