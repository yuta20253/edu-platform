package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// RequestInvitationEmail は、指定したユーザーへ、パスワード設定用のリンクを含む招待メールを送ります。
//
// 概要:
// DeliveryEnqueue は jobs へ依頼を登録し（呼び出し側のトランザクションに参加します）、
// 戻り値の InvitationResult は意味を持ちません。DeliveryImmediate はその場で送信し結果を返します。
// DeliveryImmediate の戻り値の組み合わせ:
//   - InvitationSent / InvitationSkipped: error は nil
//   - InvitationFailed: error は失敗の原因（トークン発行またはメール送信のエラー）。障害ではなく業務結果であり、
//     原因のログは呼び出し元が出します（本Contextはログを出しません）
//   - 0（結果なし）: error は処理を中断すべき障害（ユーザーの取得の失敗等。内部エラー）
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 送り先のユーザーの識別子
//   - mode: 送信の方式
//
// 戻り値:
//   - InvitationResult: 送信の結果
//   - error: 失敗の内容
//
// エラー:
//   - ErrUserIDRequired: userID が0
//   - ErrDeliveryModeRequired: mode が未指定
func (s *Service) RequestInvitationEmail(
	ctx context.Context,
	userID uint,
	mode DeliveryMode,
) (InvitationResult, error) {
	if userID == 0 {
		return 0, ErrUserIDRequired
	}

	switch mode {
	case DeliveryEnqueue:
		if err := infrastructure.EnqueueInvitationEmail(ctx, s.jobPublisher, userID); err != nil {
			return 0, apperror.NewInternal(err)
		}

		return 0, nil
	case DeliveryImmediate:
		return s.deliverInvitation(ctx, userID)
	default:
		return 0, ErrDeliveryModeRequired
	}
}

// HandleInvitationEmailJob は、招待メール送信ジョブ（user_invitation_email）のハンドラです。
//
// 概要:
// 送信成功・送信対象外は nil（完了）、送信失敗はエラー（ワーカーによる再試行）を返します。
// トークンは実行のたびに発行し直すため、再試行されても結果が変わりません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - payload: ジョブの payload
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - jobqueue.Permanent で包んだエラー: payload が不正（再試行させない）
func (s *Service) HandleInvitationEmailJob(ctx context.Context, payload []byte) error {
	userID, err := infrastructure.DecodeInvitationEmailPayload(payload)
	if err != nil {
		// payload が復号できない・user_id が無い・0 の場合は、再試行しても結果が変わらない
		return jobqueue.Permanent(err)
	}

	result, err := s.deliverInvitation(ctx, userID)

	switch result {
	case InvitationSent, InvitationSkipped:
		return nil
	case InvitationFailed:
		return fmt.Errorf("ユーザー(id=%d)への招待メールの送信に失敗しました: %w", userID, err)
	default:
		return err
	}
}

// deliverInvitation は、両方式が共有する送信手順です。
//
// 概要:
//   1. ユーザーを取得し、存在しない・無効化済みなら InvitationSkipped（招待待ちかは確認しない）
//   2. TokenIssuer でトークンを発行し、失敗なら InvitationFailed
//   3. Mailer で送信し、失敗なら InvitationFailed、成功なら InvitationSent
// 
// InvitationFailed のときは原因のエラーを、ユーザーの取得に失敗したときは (0, 内部エラー) を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 送り先のユーザーの識別子
//
// 戻り値:
//   - InvitationResult: 送信の結果
//   - error: 失敗の内容
func (s *Service) deliverInvitation(ctx context.Context, userID uint) (InvitationResult, error) {
	rows, err := infrastructure.FindUsersByIDs(ctx, s.db, []uint{userID})
	if err != nil {
		return 0, apperror.NewInternal(err)
	}

	if len(rows) == 0 || rows[0].DeletedAt != nil {
		return InvitationSkipped, nil
	}

	token, err := s.tokenIssuer.IssueInvitationToken(ctx, userID)
	if err != nil {
		return InvitationFailed, fmt.Errorf("招待トークンの発行に失敗しました: %w", err)
	}

	if sendErr := s.mailer.SendInvitationEmail(ctx, rows[0].Email, token); sendErr != nil {
		return InvitationFailed, sendErr
	}

	return InvitationSent, nil
}
