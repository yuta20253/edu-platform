package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// GetUserAttributes は指定したユーザーの基本属性をID昇順で取得します。
// 見つからないIDは結果に含めません。無効化済みのユーザーも返します。
// userIDs が空の場合は ErrUserIDsRequired を返します。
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
