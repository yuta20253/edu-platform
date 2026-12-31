package application

import "context"

// VerifyTaskUnit は、利用者のタスクに単元が紐づいていることを確かめます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
//   - ErrTaskUnitNotLinked: 単元が紐づいていない
func (s *Service) VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error {
	task, err := s.tasks.FindByIDAndUserID(ctx, taskID, userID)
	if err != nil {
		return err
	}
	if _, ok := task.UnitIDs[unitID]; !ok {
		return ErrTaskUnitNotLinked
	}

	return nil
}
