package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// schoolCheck は、通常登録で参照した高校・学年の確認結果です。
type schoolCheck struct {
	highSchoolExists bool
	gradeExists      bool
	csvManaged       bool
}

// checkSchool は、高校と学年の実在を参照します。
//
// 概要:
// ロールが高校を必要とし、高校が指定されている場合に、高校の実在・生徒コード管理対象か・
// 学年が高校に属するかを参照します。トランザクションの外で呼びます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - requirement: ロールの必須項目
//   - cmd: 登録の入力
//
// 戻り値:
//   - schoolCheck: 参照の結果
//   - error: 失敗の内容
func (u *RegisterUseCase) checkSchool(
	ctx context.Context,
	requirement valueobject.SignUpRoleRequirement,
	cmd dto.RegisterCommand,
) (schoolCheck, error) {
	var check schoolCheck

	if !requirement.RequiresHighSchool() || cmd.HighSchoolID == nil {
		return check, nil
	}

	highSchool, found, err := u.highSchools.FindHighSchoolByID(ctx, *cmd.HighSchoolID)
	if err != nil {
		return check, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	check.highSchoolExists, check.csvManaged = found, highSchool.CSVManaged

	if !found || !requirement.RequiresGrade(check.csvManaged) || cmd.GradeID == nil {
		return check, nil
	}

	check.gradeExists, err = u.grades.ExistsGradeInHighSchool(ctx, *cmd.HighSchoolID, *cmd.GradeID)
	if err != nil {
		return check, fmt.Errorf("学年の確認に失敗しました: %w", err)
	}

	return check, nil
}

// activate は、生徒コードに一致する仮アカウントを有効化します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: 検証済みの登録の入力
//
// 戻り値:
//   - dto.RegisterResult: 登録の結果
//   - error: 失敗の内容
//
// エラー:
//   - *registerValidationError: 氏名・氏名カナが空か、生徒コードの形式が不正
//   - ErrRegistrationRequirementNotMet: 高校が未指定
//   - ErrHighSchoolNotFound: 高校が無い
//   - ErrProvisionalAccountNotFound: 仮アカウントが無い
//   - ErrStudentNumberSchoolMismatch: 生徒コードと高校が合わない
//   - ErrProvisionalAccountAlreadyActivated: 有効化済み
//   - ErrAccountRoleMissing: 仮アカウントにロールが無い
//   - ErrEmailAlreadyTaken: メールアドレスが使われている
func (u *RegisterUseCase) activate(
	ctx context.Context,
	in registerInput,
) (dto.RegisterResult, error) {
	cmd := in.cmd

	if err := validateActivationNames(cmd); err != nil {
		return dto.RegisterResult{}, err
	}

	number, err := valueobject.NewStudentNumber(*cmd.StudentNumber)
	if err != nil {
		return dto.RegisterResult{}, newFieldErrors(
			apperror.FieldError{Field: fieldStudentNumber, Message: err.Error()},
		)
	}

	highSchool, err := u.findSelectedHighSchool(ctx, cmd.HighSchoolID)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	account, activatedAt, err := u.persistActivation(ctx, in, number, highSchool)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	// Account.Activate はメールアドレスを更新しないため、永続化した新しいメールアドレスを反映する
	originalEmail := account.Email.String()
	account.Email = in.email

	// 通知の失敗は、確定済みの有効化の成功に影響させないため、戻り値は捨てる。
	// 送信に失敗したことの記録は、AccountActivationNotifier の実装の責務であり、ここでは行わない。
	_ = u.notifier.NotifyAccountActivated(ctx, AccountActivationMail{
		AccountID:     account.ID,
		OriginalEmail: originalEmail,
		NewEmail:      in.email.String(),
		ActivatedAt:   activatedAt,
	})

	return u.result(ctx, account, cmd.RoleName, true)
}

// validateActivationNames は、有効化では氏名・氏名カナが必須であることを検証します。
//
// 引数:
//   - cmd: 登録の入力
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *registerValidationError: 氏名か氏名カナが空
func validateActivationNames(cmd dto.RegisterCommand) error {
	var fields []apperror.FieldError

	if strings.TrimSpace(cmd.Name) == "" {
		fields = append(fields, apperror.FieldError{Field: fieldName, Message: nameBlankMessage})
	}

	if strings.TrimSpace(cmd.NameKana) == "" {
		fields = append(fields, apperror.FieldError{Field: fieldNameKana, Message: nameKanaBlankMessage})
	}

	if len(fields) == 0 {
		return nil
	}

	return newFieldErrors(fields...)
}

// isSpecified は、生徒コードが指定されたか（nil・空白だけでないか）を返します。
//
// 引数:
//   - studentNumber: 生徒コード
//
// 戻り値:
//   - bool: 指定されていれば真
func isSpecified(studentNumber *string) bool {
	return studentNumber != nil && strings.TrimSpace(*studentNumber) != ""
}
