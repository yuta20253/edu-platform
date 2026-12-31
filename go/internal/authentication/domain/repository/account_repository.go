// Package repository は authentication Context の Repository Interface を定義します。
package repository

import (
	"context"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// CreateAccountParams は自己登録によるアカウント作成の入力です。
type CreateAccountParams struct {
	Email        valueobject.Email
	PasswordHash string
	UserRoleID   uint
	HighSchoolID *uint
	GradeID      *uint
	Name         string
	NameKana     string
}

// ActivateAccountParams は仮アカウント有効化の入力です。
type ActivateAccountParams struct {
	Email        valueobject.Email
	PasswordHash string
	Name         string
	NameKana     string
	ActivatedAt  time.Time
}

// AccountRepository は users テーブルのアカウントを読み書きします。
type AccountRepository interface {
	// FindByID は、IDで検索します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: アカウントの識別子
	//
	// 戻り値:
	//   - *entity.Account: アカウント
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrAccountNotFound: 退会済みか不存在
	FindByID(ctx context.Context, id uint) (*entity.Account, error)
	// FindByEmail は、メールアドレスで検索します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - email: メールアドレス
	//
	// 戻り値:
	//   - *entity.Account: アカウント
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrAccountNotFound: 退会済みか不存在
	FindByEmail(ctx context.Context, email valueobject.Email) (*entity.Account, error)
	// FindByResetToken は、リセットトークンのダイジェストで検索します。
	//
	// 概要:
	// 退会済みを除外しません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - tokenDigest: トークンのダイジェスト
	//
	// 戻り値:
	//   - *entity.Account: アカウント
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrAccountNotFound: 該当が無い
	FindByResetToken(ctx context.Context, tokenDigest string) (*entity.Account, error)
	// FindByStudentNumber は、生徒コードで仮アカウントを検索します。
	//
	// 概要:
	// 退会済みを除外します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - studentNumber: 生徒コード
	//
	// 戻り値:
	//   - *entity.Account: アカウント
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrAccountNotFound: 該当が無い
	FindByStudentNumber(ctx context.Context, studentNumber string) (*entity.Account, error)
	// Create は、アカウントを新規作成します（自己登録のみ）。
	//
	// 概要:
	// activated_at は設定しません。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - params: 作成する内容
	//
	// 戻り値:
	//   - *entity.Account: 作成したアカウント
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrEmailAlreadyTaken: メールアドレスの重複
	Create(ctx context.Context, params CreateAccountParams) (*entity.Account, error)
	// ActivateProvisionalAccount は、仮アカウントを入力内容で更新し、activated_at を設定します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//   - params: 更新する内容
	//
	// 戻り値:
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrProvisionalAccountAlreadyActivated: 有効化済み・招待リンクでパスワード設定済み・退会済みのいずれかで更新されなかった
	//   - ErrEmailAlreadyTaken: メールアドレスの重複
	ActivateProvisionalAccount(ctx context.Context, accountID uint, params ActivateAccountParams) error
	// UpdateJTI は、jti を更新します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//   - newJTI: 新しい jti
	//
	// 戻り値:
	//   - error: 失敗の内容
	UpdateJTI(ctx context.Context, accountID uint, newJTI string) error
	// SaveResetToken は、リセットトークンのダイジェストと発行日時を保存します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//   - tokenDigest: トークンのダイジェスト
	//   - issuedAt: 発行日時
	//
	// 戻り値:
	//   - error: 失敗の内容
	SaveResetToken(ctx context.Context, accountID uint, tokenDigest string, issuedAt time.Time) error
	// UpdatePasswordAndConsumeResetToken は、パスワードの更新とリセットトークンの消費を1回の更新で行います。
	//
	// 概要:
	// パスワードハッシュの更新・リセットトークンのクリア・招待状態の反映を行います。
	// tokenDigest がまだ保存されている（未消費の）場合だけ更新します（同じトークンの二重使用を防ぐ）。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//   - tokenDigest: トークンのダイジェスト
	//   - newPasswordHash: 新しいハッシュ
	//   - passwordResetRequired: 更新後の招待状態
	//
	// 戻り値:
	//   - bool: 更新した行が無ければ偽
	//   - error: 失敗の内容
	UpdatePasswordAndConsumeResetToken(
		ctx context.Context,
		accountID uint,
		tokenDigest string,
		newPasswordHash string,
		passwordResetRequired bool,
	) (consumed bool, err error)
}
