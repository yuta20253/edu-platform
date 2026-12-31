package application

import "context"

// FindTask は、利用者のタスクの参照を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - TaskRef: タスクの参照
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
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
