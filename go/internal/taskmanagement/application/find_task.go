package application

import "context"

// FindTask は、利用者のタスクの参照を返します。無い場合は ErrTaskNotFound です。
func (s *Service) FindTask(ctx context.Context, taskID, userID uint) (TaskRef, error) {
	found, err := s.tasks.FindByIDAndUserID(ctx, taskID, userID)
	if err != nil {
		return TaskRef{}, err
	}

	ref := TaskRef{AlreadyCompleted: found.Task.Status == TaskStatusCompleted}
	if goalID := found.Task.GoalID; goalID != 0 {
		ref.GoalID = &goalID
	}

	return ref, nil
}
