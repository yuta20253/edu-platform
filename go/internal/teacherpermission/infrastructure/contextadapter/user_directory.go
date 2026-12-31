// Package contextadapter は、他Contextが公開する参照操作を呼び出して、
// teacher-permission Context の application.UserDirectory・GradeDirectory を実装します。
package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

// userFinder は、アダプタが使う user Context の操作です。本番では *user.Context を渡します。
type userFinder interface {
	GetUserAttributes(ctx context.Context, userIDs []uint) ([]user.UserAttributes, error)
	CountUsers(
		ctx context.Context, cond user.SearchCondition, unit user.AggregateUnit,
	) ([]user.CountResult, error)
}

type userDirectory struct {
	finder userFinder
}

// NewUserDirectory は、user Context を参照する UserDirectory を返します。
func NewUserDirectory(finder userFinder) application.UserDirectory {
	return &userDirectory{finder: finder}
}

// GetUserAttributes は、user Context の属性を本Contextの型へ変換して返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: ユーザーの識別子の一覧
//
// 戻り値:
//   - []application.UserAttributes: ユーザーの基本属性の一覧
//   - error: 失敗の内容
func (d *userDirectory) GetUserAttributes(
	ctx context.Context,
	userIDs []uint,
) ([]application.UserAttributes, error) {
	attrs, err := d.finder.GetUserAttributes(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("ユーザーの属性の取得に失敗しました: %w", err)
	}

	result := make([]application.UserAttributes, 0, len(attrs))
	for _, a := range attrs {
		result = append(result, application.UserAttributes{
			UserID:       a.ID,
			Name:         a.Name,
			NameKana:     a.NameKana,
			HighSchoolID: a.HighSchoolID,
			Role:         string(a.Role),
			Deactivated:  a.Deactivated,
			GradeID:      a.GradeID,
		})
	}

	return result, nil
}

// CountActiveTeachers は、同校の有効な教員のうち excludeUserID を除いた人数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//   - excludeUserID: 数えないユーザーの識別子
//
// 戻り値:
//   - int: 有効な教員の人数
//   - error: 失敗の内容
func (d *userDirectory) CountActiveTeachers(
	ctx context.Context,
	highSchoolID, excludeUserID uint,
) (int, error) {
	cond := user.SearchCondition{
		Roles:         []user.Role{user.RoleTeacher},
		HighSchoolIDs: []uint{highSchoolID},
		ExcludeIDs:    []uint{excludeUserID},
		Deactivated:   user.ActiveOnly,
	}

	results, err := d.finder.CountUsers(ctx, cond, user.AggregateNone)
	if err != nil {
		return 0, fmt.Errorf("有効な教員の人数の取得に失敗しました: %w", err)
	}

	total := 0
	for _, r := range results {
		total += int(r.Count)
	}

	return total, nil
}
