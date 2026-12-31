package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// UpdateTeacherPermissionUseCase は、教員の権限を更新します。
// 教師・管理者のどちらの経路からも呼ばれます。
type UpdateTeacherPermissionUseCase struct {
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
	guard       *service.TeacherPermissionUpdateGuard
	tx          transaction.TransactionManager
}

// NewUpdateTeacherPermissionUseCase は UpdateTeacherPermissionUseCase を返します。
func NewUpdateTeacherPermissionUseCase(
	permissions repository.TeacherPermissionRepository,
	users application.UserDirectory,
	guard *service.TeacherPermissionUpdateGuard,
	tx transaction.TransactionManager,
) *UpdateTeacherPermissionUseCase {
	return &UpdateTeacherPermissionUseCase{
		permissions: permissions, users: users, guard: guard, tx: tx,
	}
}

// updateInput は、検証済みの更新後の値です。
type updateInput struct {
	scope       valueobject.GradeScope
	flag        valueobject.ManageOtherTeachersFlag
	lockVersion *int
}

// Execute は、権限を更新します。
//
// 概要:
// 判定は、対象の特定（404）、操作者の権限（403）、本文のキーの欠落（400）・lock_version の指定（422）、
// 自己更新・最後の有効教員（422）、項目の誤り・不正なgrade_scope（422）の順に行い、
// 更新の実行時に版が一致しなければ409にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 操作者・対象の教員・更新する値
//
// 戻り値:
//   - dto.UpdateTeacherPermissionResult: 更新後の権限
//   - error: 失敗の内容
//
// エラー:
//   - 400: 本文にキーが無い
//   - 403: 操作者に他教員を管理する権限が無い
//   - 404: 対象の教員が見つからない、または対象に権限レコードが無い
//   - 409: 版が現在の値と一致しない
//   - 422: lock_version の指定や項目の誤り、自己更新、最後の有効な教員の更新
func (u *UpdateTeacherPermissionUseCase) Execute(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
) (dto.UpdateTeacherPermissionResult, error) {
	in := updateInput{
		flag:        valueobject.NewManageOtherTeachersFlag(cmd.ManageOtherTeachers),
		lockVersion: cmd.LockVersion,
	}

	var result dto.UpdateTeacherPermissionResult

	err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var updateErr error
		result, updateErr = u.update(ctx, cmd, in)

		return updateErr
	})
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, toAppError(err)
	}

	return result, nil
}

func (u *UpdateTeacherPermissionUseCase) update(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
	in updateInput,
) (dto.UpdateTeacherPermissionResult, error) {
	schoolID, operator, err := u.resolveScope(ctx, cmd)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	record, err := u.permissions.FindByTeacherID(ctx, schoolID, cmd.TeacherID)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}
	if record == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	if err = u.guard.AuthorizeOperator(operator); err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	// 本文の形の誤りは、権限判定の後・lock_version の確認の位置で返す
	if cmd.RequestError != nil {
		return dto.UpdateTeacherPermissionResult{}, cmd.RequestError
	}

	if in.lockVersion == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrLockVersionRequired
	}

	// 権限レコードが無い対象は更新できない
	if record.Permission == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	if err = u.protect(ctx, cmd, schoolID, operator, record.Permission); err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	// 項目の誤りは、自己更新・最後の教員の判定の後に返す
	if cmd.FieldError != nil {
		return dto.UpdateTeacherPermissionResult{}, cmd.FieldError
	}

	scope, err := valueobject.NewGradeScope(cmd.GradeScope)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}
	in.scope = scope

	return u.apply(ctx, record, in)
}
