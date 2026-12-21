package usecase

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// create は通常登録を行います。高校・学年の参照はトランザクションの外で行い、作成だけをトランザクションにします。
func (u *RegisterUseCase) create(
	ctx context.Context,
	in registerInput,
) (dto.RegisterResult, error) {
	cmd := in.cmd
	requirement := valueobject.NewSignUpRoleRequirement(cmd.RoleName)

	school, err := u.checkSchool(ctx, requirement, cmd)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	err = u.eligibility.Validate(
		requirement, cmd.HighSchoolID, cmd.GradeID, nil,
		school.highSchoolExists, school.gradeExists, school.csvManaged,
	)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	hash, err := u.hasher.Hash(in.password.Reveal())
	if err != nil {
		return dto.RegisterResult{}, fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	params := repository.CreateAccountParams{
		Email: in.email, PasswordHash: hash, UserRoleID: in.roleID,
		Name: cmd.Name, NameKana: cmd.NameKana,
	}
	// 管理者は高校・学年を持たないため、送られても保存しない
	if requirement.RequiresHighSchool() {
		params.HighSchoolID, params.GradeID = cmd.HighSchoolID, cmd.GradeID
	}

	var account *entity.Account

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var createErr error

		account, createErr = u.accounts.Create(ctx, params)

		return createErr
	})
	if err != nil {
		return dto.RegisterResult{}, fmt.Errorf("アカウントの作成に失敗しました: %w", err)
	}

	return u.result(ctx, account, cmd.RoleName, false)
}
