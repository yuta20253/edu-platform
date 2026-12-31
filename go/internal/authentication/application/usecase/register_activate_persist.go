package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// findSelectedHighSchool は、選択された高校を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - application.HighSchoolSummary: 高校
//   - error: 失敗の内容
//
// エラー:
//   - ErrRegistrationRequirementNotMet: 高校が未指定
//   - ErrHighSchoolNotFound: 高校が無い
func (u *RegisterUseCase) findSelectedHighSchool(
	ctx context.Context,
	highSchoolID *uint,
) (application.HighSchoolSummary, error) {
	if highSchoolID == nil {
		return application.HighSchoolSummary{}, domainerrors.ErrRegistrationRequirementNotMet
	}

	highSchool, found, err := u.highSchools.FindHighSchoolByID(ctx, *highSchoolID)
	if err != nil {
		return application.HighSchoolSummary{}, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	if !found {
		return application.HighSchoolSummary{}, domainerrors.ErrHighSchoolNotFound
	}

	return highSchool, nil
}

// persistActivation は、仮アカウントの検索から永続化までを1つのトランザクションで行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: 検証済みの登録の入力
//   - number: 生徒コード
//   - highSchool: 選択された高校
//
// 戻り値:
//   - *entity.Account: 有効化したアカウント
//   - time.Time: 有効化日時
//   - error: 失敗の内容
//
// エラー:
//   - ErrProvisionalAccountNotFound: 仮アカウントが無い
//   - ErrStudentNumberSchoolMismatch: 生徒コードと高校が合わない
//   - ErrProvisionalAccountAlreadyActivated: 有効化済み
//   - ErrAccountRoleMissing: 仮アカウントにロールが無い
//   - ErrEmailAlreadyTaken: メールアドレスが使われている
func (u *RegisterUseCase) persistActivation(
	ctx context.Context,
	in registerInput,
	number valueobject.StudentNumber,
	highSchool application.HighSchoolSummary,
) (*entity.Account, time.Time, error) {
	// ハッシュ化は検索結果に依存しないため、DB接続を握るトランザクションの外で行う
	hash, hashErr := u.hasher.Hash(in.password.Reveal())
	if hashErr != nil {
		return nil, time.Time{}, fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", hashErr)
	}

	var (
		account     *entity.Account
		activatedAt time.Time
	)

	err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		found, err := u.accounts.FindByStudentNumber(ctx, number.String())
		if err != nil && !errors.Is(err, domainerrors.ErrAccountNotFound) {
			return fmt.Errorf("仮アカウントの検索に失敗しました: %w", err)
		}

		// 仮アカウントが無い場合、found は nil で、Authorize が ErrProvisionalAccountNotFound を返す
		if err = u.activation.Authorize(found, number, highSchool.ID, highSchool.SchoolCode); err != nil {
			return err
		}

		activatedAt = time.Now()

		if err = found.Activate(activatedAt); err != nil {
			return err
		}

		err = u.accounts.ActivateProvisionalAccount(ctx, found.ID, repository.ActivateAccountParams{
			Email: in.email, PasswordHash: hash, Name: in.cmd.Name, NameKana: in.cmd.NameKana,
			ActivatedAt: activatedAt,
		})
		if err != nil {
			return fmt.Errorf("仮アカウントの有効化に失敗しました: %w", err)
		}

		account = found

		return nil
	})
	if err != nil {
		return nil, time.Time{}, err
	}

	return account, activatedAt, nil
}

// result は、ユーザー情報一式を合成して RegisterResult にします。
//
// 概要:
// トランザクション確定後に呼びます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - account: 対象のアカウント
//   - roleName: ロール名
//   - activated: 仮アカウントの有効化なら真
//
// 戻り値:
//   - dto.RegisterResult: 登録の結果
//   - error: 失敗の内容
func (u *RegisterUseCase) result(
	ctx context.Context,
	account *entity.Account,
	roleName string,
	activated bool,
) (dto.RegisterResult, error) {
	detail, err := u.assembler.Assemble(ctx, account, roleName)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	return dto.RegisterResult{User: detail, Activated: activated}, nil
}
