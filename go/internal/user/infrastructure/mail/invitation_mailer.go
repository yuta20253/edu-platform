// Package mail は招待メールの組み立てと、送信の委譲先（Sender）を提供します。
// 件名・本文・リンクは既存の招待メールと同じ内容です。
package mail

import (
	"context"
	"fmt"
	"net/url"
)

const invitationSubject = "edu platform へのご招待"

// Sender はメールの実送信です。
type Sender interface {
	// Send は、メールを1通送ります。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - to: 宛先のメールアドレス
	//   - subject: 件名
	//   - body: 本文
	//
	// 戻り値:
	//   - error: 失敗の内容
	Send(ctx context.Context, to, subject, body string) error
}

// NopSender は何も送らないスタブです。宛先・件名・本文（トークン・リンクを含む）をログに出力しません。
type NopSender struct{}

// Send は、何もせず nil を返します。
//
// 戻り値:
//   - error: 常に nil
func (NopSender) Send(context.Context, string, string, string) error { return nil }

// InvitationMailer は招待メールを組み立て、Sender へ送信を委ねます。
type InvitationMailer struct {
	frontendURL string
	sender      Sender
}

// NewInvitationMailer は InvitationMailer を返します。frontendURL はリンクの基点です。
func NewInvitationMailer(frontendURL string, sender Sender) *InvitationMailer {
	return &InvitationMailer{frontendURL: frontendURL, sender: sender}
}

// SendInvitationEmail は、招待メールを組み立て、Sender へ渡します。
//
// 概要:
// 件名は「edu platform へのご招待」で、本文にリンク {frontendURL}/password/reset/{rawToken}?email={to} を含みます。
// rawToken と to は URL エンコードします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - to: 宛先のメールアドレス
//   - rawToken: 発行したトークン
//
// 戻り値:
//   - error: 失敗の内容
func (m *InvitationMailer) SendInvitationEmail(
	ctx context.Context,
	to string,
	rawToken string,
) error {
	link := m.frontendURL + "/password/reset/" + url.PathEscape(rawToken) +
		"?email=" + url.QueryEscape(to)
	body := "edu platform に招待されました。\n" +
		"以下のリンクからパスワードを設定してください。\n\n" + link

	if err := m.sender.Send(ctx, to, invitationSubject, body); err != nil {
		return fmt.Errorf("招待メールの送信に失敗しました: %w", err)
	}

	return nil
}
