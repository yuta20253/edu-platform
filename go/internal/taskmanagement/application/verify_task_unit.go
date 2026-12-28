package application

import "context"

// VerifyTaskUnit は、利用者のタスクに単元が紐づいていることを確かめます。
// タスクが無い場合は ErrTaskNotFound、紐づいていない場合は ErrTaskUnitNotLinked です。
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
