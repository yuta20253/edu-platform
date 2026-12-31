package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
)

// ShowTeacherPermissionUseCase は、同校の教員1人の権限詳細を返します。
// 読み取りのみで、トランザクションは使いません。
type ShowTeacherPermissionUseCase struct {
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
}

// NewShowTeacherPermissionUseCase は ShowTeacherPermissionUseCase を返します。
func NewShowTeacherPermissionUseCase(
	permissions repository.TeacherPermissionRepository,
	users application.UserDirectory,
) *ShowTeacherPermissionUseCase {
	return &ShowTeacherPermissionUseCase{permissions: permissions, users: users}
}

// Execute は、同校の query.TeacherID の権限詳細を返します。
//
// 概要:
// 権限レコードが無い教員は、Permission が nil のまま返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: 操作者と対象の教員
//
// 戻り値:
//   - dto.ShowTeacherPermissionResult: 教員の権限詳細
//   - error: 失敗の内容
//
// エラー:
//   - 404 / ErrTargetTeacherNotFound: 対象が見つからない（他校・無効化済みを含む）
func (u *ShowTeacherPermissionUseCase) Execute(
	ctx context.Context,
	query dto.ShowTeacherPermissionQuery,
) (dto.ShowTeacherPermissionResult, error) {
	result, err := u.show(ctx, query)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, toAppError(err)
	}

	return result, nil
}

func (u *ShowTeacherPermissionUseCase) show(
	ctx context.Context,
	query dto.ShowTeacherPermissionQuery,
) (dto.ShowTeacherPermissionResult, error) {
	_, schoolID, err := resolveOperator(ctx, u.users, query.RequestingTeacher.TeacherID)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, err
	}

	record, err := u.permissions.FindByTeacherID(ctx, schoolID, query.TeacherID)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, err
	}
	if record == nil {
		return dto.ShowTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	return dto.ShowTeacherPermissionResult{Permission: toSummary(*record)}, nil
}
