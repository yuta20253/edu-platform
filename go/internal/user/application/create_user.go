package application

import (
	"context"
	"errors"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// createUser は、infrastructure の作成を呼び、メールアドレスの一意制約違反を email の taken に変換します。
//
// 概要:
// 生徒番号の一意制約違反はそのまま返します（呼び出し側が再発行の契機にする）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - p: 作成するユーザーの値
//
// 戻り値:
//   - uint: 作成したユーザーの識別子
//   - error: 失敗の内容
//
// エラー:
//   - ValidationError（422）: 使用済みのメールアドレス
//   - infrastructure.ErrStudentNumberTaken: 使用済みの生徒番号
func (s *Service) createUser(ctx context.Context, p infrastructure.CreateUserParams) (uint, error) {
	id, err := infrastructure.CreateUser(ctx, s.db, s.jobPublisher, p)

	switch {
	case err == nil:
		return id, nil
	case errors.Is(err, infrastructure.ErrEmailTaken):
		var v validationErrors
		v.add(fieldEmail, msgTaken)

		return 0, v.err()
	case errors.Is(err, infrastructure.ErrStudentNumberTaken):
		return 0, err
	default:
		return 0, apperror.NewInternal(err)
	}
}
