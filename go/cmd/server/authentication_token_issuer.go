package main

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/user"
)

// setupTokenIssuer は、アダプタが使う authentication の操作です。
// 本番では *authentication.Context を渡します。
type setupTokenIssuer interface {
	IssuePasswordSetupToken(ctx context.Context, accountID uint) (rawToken string, err error)
}

// tokenIssuer は、user へ渡す TokenIssuer です。
// authentication は user の後に組み立てるため、issuer は組み立ての後から差し込みます。
type tokenIssuer struct {
	issuer setupTokenIssuer
}

var _ user.TokenIssuer = (*tokenIssuer)(nil)

// IssueInvitationToken は、招待メールに載せるパスワード設定トークンの生の値を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - string: トークンの生の値
//   - error: 失敗の内容
func (i *tokenIssuer) IssueInvitationToken(ctx context.Context, userID uint) (string, error) {
	token, err := i.issuer.IssuePasswordSetupToken(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("パスワード設定トークンの発行に失敗しました: %w", err)
	}

	return token, nil
}
