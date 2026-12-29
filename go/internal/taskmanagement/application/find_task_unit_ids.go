package application

import "context"

// FindTaskUnitIDs は、タスクに紐づく単元の識別子を昇順で返します。該当が無い場合は空のスライスです。
// 所有者では絞り込まないため、認可は呼び出し側が行います。
func (s *Service) FindTaskUnitIDs(ctx context.Context, taskID uint) ([]uint, error) {
	ids, err := s.links.FindUnitIDsByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	return ids.Slice(), nil
}
