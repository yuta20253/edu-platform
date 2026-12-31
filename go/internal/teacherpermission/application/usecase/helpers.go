package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
)

// resolveOperator は、操作者の属性と所属校を取得します。
//
// 概要:
// 見つからない、または所属校が未設定の場合は内部エラーです（所属校を前提とする処理ができないため）。
// 一覧・詳細・更新で共通です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - users: ユーザーの参照先
//   - userID: 操作者の識別子
//
// 戻り値:
//   - application.UserAttributes: 操作者の属性
//   - uint: 操作者の所属校の識別子
//   - error: 失敗の内容
func resolveOperator(
	ctx context.Context,
	users application.UserDirectory,
	userID uint,
) (application.UserAttributes, uint, error) {
	attrs, err := users.GetUserAttributes(ctx, []uint{userID})
	if err != nil {
		return application.UserAttributes{}, 0, err
	}

	if len(attrs) == 0 {
		return application.UserAttributes{}, 0, apperror.NewInternal(
			fmt.Errorf("操作者(id=%d)が見つかりません", userID))
	}

	if attrs[0].HighSchoolID == nil {
		return application.UserAttributes{}, 0, apperror.NewInternal(
			errors.New("操作者の所属校が未設定です"))
	}

	return attrs[0], *attrs[0].HighSchoolID, nil
}

// toSummary は、Repositoryの記録を出力用の TeacherPermissionSummary へ変換します。
//
// 引数:
//   - record: 教員と権限の記録
//
// 戻り値:
//   - dto.TeacherPermissionSummary: 教員の権限の概要。権限レコードが無い教員は Permission が nil
func toSummary(record repository.TeacherPermissionRecord) dto.TeacherPermissionSummary {
	summary := dto.TeacherPermissionSummary{
		TeacherID:       record.TeacherID,
		TeacherName:     record.TeacherName,
		TeacherNameKana: record.TeacherNameKana,
	}

	if p := record.Permission; p != nil {
		summary.Permission = &dto.PermissionSummary{
			ID:                  p.ID,
			GradeScope:          p.GradeScope.String(),
			ManageOtherTeachers: p.ManageOtherTeachers.CanManage(),
			LockVersion:         p.LockVersion,
		}
	}

	return summary
}
