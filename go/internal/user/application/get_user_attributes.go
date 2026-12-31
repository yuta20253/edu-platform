package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// GetUserAttributes は、指定したユーザーの基本属性をID昇順で取得します。
//
// 概要:
// 見つからないIDは結果に含めません。無効化済みのユーザーも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: ユーザーの識別子の一覧
//
// 戻り値:
//   - []UserAttributes: ユーザーの基本属性の一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrUserIDsRequired: userIDs が空
func (s *Service) GetUserAttributes(ctx context.Context, userIDs []uint) ([]UserAttributes, error) {
	if len(userIDs) == 0 {
		return nil, ErrUserIDsRequired
	}

	rows, err := infrastructure.FindUsersByIDs(ctx, s.db, userIDs)
	if err != nil {
		return nil, apperror.NewInternal(err)
	}

	return toUserAttributesList(rows)
}
