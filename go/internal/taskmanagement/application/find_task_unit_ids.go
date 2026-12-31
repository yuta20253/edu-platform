package application

import "context"

// FindTaskUnitIDs は、タスクに紐づく単元の識別子を昇順で返します。
//
// 概要:
// 所有者では絞り込まないため、認可は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - []uint: 単元の識別子。該当が無い場合は空のスライス
//   - error: 失敗の内容
func (s *Service) FindTaskUnitIDs(ctx context.Context, taskID uint) ([]uint, error) {
	ids, err := s.links.FindUnitIDsByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	return ids.Slice(), nil
}
