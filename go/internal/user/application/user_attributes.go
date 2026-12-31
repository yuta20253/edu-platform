package application

import (
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

func toUserAttributesList(rows []infrastructure.UserRow) ([]UserAttributes, error) {
	attrs := make([]UserAttributes, 0, len(rows))

	for _, r := range rows {
		a, err := toUserAttributes(r)
		if err != nil {
			return nil, err
		}

		attrs = append(attrs, a)
	}

	return attrs, nil
}

// toUserAttributes は、参照結果の行を UserAttributes へ変換します。
//
// 概要:
// 役割が未知（0〜3以外・未設定）の場合は内部エラーを返し、Role を空のまま返しません。
//
// 引数:
//   - r: 参照結果の行
//
// 戻り値:
//   - UserAttributes: ユーザーの基本属性
//   - error: 失敗の内容
func toUserAttributes(r infrastructure.UserRow) (UserAttributes, error) {
	role, err := roleFromName(r.RoleName)
	if err != nil {
		return UserAttributes{}, apperror.NewInternal(
			fmt.Errorf("ユーザー(id=%d)の役割を変換できません: %w", r.ID, err))
	}

	return UserAttributes{
		ID:                  r.ID,
		Email:               r.Email,
		Name:                derefString(r.Name),
		NameKana:            derefString(r.NameKana),
		Role:                role,
		HighSchoolID:        r.HighSchoolID,
		GradeID:             r.GradeID,
		SchoolClassID:       r.SchoolClassID,
		StudentNumber:       r.StudentNumber,
		InvitationCompleted: !r.PasswordResetRequired,
		Deactivated:         r.DeletedAt != nil,
	}, nil
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// createdAttributes は、作成した値から UserAttributes を組み立てます。
//
// 引数:
//   - id: 作成したユーザーの識別子
//   - role: 役割
//   - p: 作成に使った値
//
// 戻り値:
//   - UserAttributes: ユーザーの基本属性
func createdAttributes(id uint, role Role, p infrastructure.CreateUserParams) UserAttributes {
	return UserAttributes{
		ID:                  id,
		Email:               p.Email,
		Name:                derefString(p.Name),
		NameKana:            derefString(p.NameKana),
		Role:                role,
		HighSchoolID:        p.HighSchoolID,
		GradeID:             p.GradeID,
		SchoolClassID:       p.SchoolClassID,
		StudentNumber:       p.StudentNumber,
		InvitationCompleted: !p.PasswordResetRequired,
	}
}
