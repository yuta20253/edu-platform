package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
)

// InvitationEmailJobType は招待メール送信依頼のジョブ種別です。
const InvitationEmailJobType = "user_invitation_email"

// invitationEmailPayload は招待メール送信依頼の payload です。
// パスワード設定用トークンは含めません（ジョブの実行時に発行します）。
type invitationEmailPayload struct {
	UserID uint `json:"user_id"`
}

// enqueueInvitationEmail は、招待メール送信依頼を jobs へ登録します。
//
// 概要:
// ctx にトランザクションがあればそれに参加します（JobPublisher の実装による）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - publisher: ジョブの登録先
//   - userID: 送り先のユーザーの識別子
//
// 戻り値:
//   - error: 失敗の内容
func enqueueInvitationEmail(
	ctx context.Context,
	publisher jobqueue.JobPublisher,
	userID uint,
) error {
	err := publisher.Publish(ctx, InvitationEmailJobType,
		invitationEmailPayload{UserID: userID}, time.Now())
	if err != nil {
		return fmt.Errorf("招待メール送信依頼の登録に失敗しました: %w", err)
	}

	return nil
}

// EnqueueInvitationEmail は、招待メール送信依頼を jobs へ登録します。
//
// 概要:
// 作成操作を伴わない招待メールの送信依頼（登録方式）です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - publisher: ジョブの登録先
//   - userID: 送り先のユーザーの識別子
//
// 戻り値:
//   - error: 失敗の内容
func EnqueueInvitationEmail(
	ctx context.Context,
	publisher jobqueue.JobPublisher,
	userID uint,
) error {
	return enqueueInvitationEmail(ctx, publisher, userID)
}

// DecodeInvitationEmailPayload は、招待メール送信依頼の payload からユーザーIDを取り出します。
//
// 引数:
//   - payload: ジョブの payload
//
// 戻り値:
//   - uint: ユーザーの識別子
//   - error: 失敗の内容
func DecodeInvitationEmailPayload(payload []byte) (uint, error) {
	var p invitationEmailPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return 0, fmt.Errorf("招待メール送信依頼のpayloadの解析に失敗しました: %w", err)
	}

	if p.UserID == 0 {
		return 0, errors.New("招待メール送信依頼のpayloadにユーザーIDがありません")
	}

	return p.UserID, nil
}
