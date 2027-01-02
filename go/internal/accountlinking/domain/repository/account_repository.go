// Package repository は account-linking Context の Repository のインターフェースを定義します。
package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

// AccountRepository は、連携に使うアカウントの学籍情報を読み書きします。
type AccountRepository interface {
	// FindMergeCandidateByStudentNumber は、生徒番号で統合元の候補を探します。
	//
	// 概要:
	// 削除されていないアカウントだけを対象にします。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - studentNumber: 生徒番号
	//
	// 戻り値:
	//   - *entity.MergeCandidateAccount: 統合元の候補
	//   - error: 失敗の内容
	//
	// エラー:
	//   - domainerrors.ErrMergeCandidateNotFound: 該当するアカウントが無い
	FindMergeCandidateByStudentNumber(
		ctx context.Context, studentNumber valueobject.StudentNumber,
	) (*entity.MergeCandidateAccount, error)
	// FindTargetAccountByID は、統合先のアカウントを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - *entity.TargetAccount: 統合先のアカウント
	//   - error: 失敗の内容
	FindTargetAccountByID(ctx context.Context, userID uint) (*entity.TargetAccount, error)
	// ExistsUsageData は、アカウントに紐づく利用データがあるかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - candidateUserID: 統合元の利用者の識別子
	//
	// 戻り値:
	//   - bool: 1件でもあれば真
	//   - error: 失敗の内容
	ExistsUsageData(ctx context.Context, candidateUserID uint) (bool, error)
	// UpdateRegistration は、統合先の学籍情報を更新します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - target: 学籍情報をコピーした統合先
	//
	// 戻り値:
	//   - error: 失敗の内容
	UpdateRegistration(ctx context.Context, target *entity.TargetAccount) error
	// MarkMerged は、統合元を論理削除し、生徒番号を空にします。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - candidate: 統合元
	//
	// 戻り値:
	//   - error: 失敗の内容
	MarkMerged(ctx context.Context, candidate *entity.MergeCandidateAccount) error
}
