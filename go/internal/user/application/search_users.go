package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// SearchUsers は、条件に一致するユーザーの一覧を ID 昇順で取得します。
//
// 概要:
// ページネーションは行いません。
// 絞り込み条件は IDs・Roles・HighSchoolIDs・GradeIDs・SchoolClassID です
// （InvitationCompleted・ExcludeIDs は数えません）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cond: 検索条件
//
// 戻り値:
//   - []UserAttributes: ユーザーの基本属性の一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrDeactivatedScopeRequired: Deactivated が指定されていない
//   - ErrSearchConditionRequired: 絞り込み条件がいずれも無い
func (s *Service) SearchUsers(ctx context.Context, cond SearchCondition) ([]UserAttributes, error) {
	if !validDeactivatedScope(cond.Deactivated) {
		return nil, ErrDeactivatedScopeRequired
	}

	if !hasNarrowingCondition(cond) {
		return nil, ErrSearchConditionRequired
	}

	filter, err := toUserFilter(cond)
	if err != nil {
		return nil, err
	}

	rows, err := infrastructure.SearchUsers(ctx, s.db, filter)
	if err != nil {
		return nil, apperror.NewInternal(err)
	}

	return toUserAttributesList(rows)
}

func hasNarrowingCondition(cond SearchCondition) bool {
	return len(cond.IDs) > 0 || len(cond.Roles) > 0 || len(cond.HighSchoolIDs) > 0 ||
		len(cond.GradeIDs) > 0 || cond.SchoolClassID != nil
}
