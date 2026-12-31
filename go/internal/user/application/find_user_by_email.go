package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// FindUserByEmail は、メールアドレスに一致するユーザーを1件取得します。
//
// 概要:
// 照合前に前後の空白を除去し小文字化します。無効化済みのユーザーも対象とします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - email: メールアドレス
//
// 戻り値:
//   - UserAttributes: 一致したユーザーの基本属性
//   - bool: 該当しない場合、形式が不正な場合は偽
//   - error: 失敗の内容
//
// エラー:
//   - ErrLookupEmailRequired: email が空（空白のみを含む）
func (s *Service) FindUserByEmail(
	ctx context.Context,
	email string,
) (attrs UserAttributes, found bool, err error) {
	normalized := normalizeEmail(email)
	if normalized == "" {
		return UserAttributes{}, false, ErrLookupEmailRequired
	}

	if !emailPattern.MatchString(normalized) {
		return UserAttributes{}, false, nil
	}

	row, found, err := infrastructure.FindUserByEmail(ctx, s.db, normalized)
	if err != nil {
		return UserAttributes{}, false, apperror.NewInternal(err)
	}

	if !found {
		return UserAttributes{}, false, nil
	}

	attrs, err = toUserAttributes(row)
	if err != nil {
		return UserAttributes{}, false, err
	}

	return attrs, true, nil
}
