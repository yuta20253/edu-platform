package application

import (
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

func validDeactivatedScope(d DeactivatedScope) bool {
	return d == ActiveOnly || d == IncludeDeactivated
}

// toUserFilter は検索条件を infrastructure の条件へ変換します。役割は user_roles.name の整数へ戻します。
func toUserFilter(cond SearchCondition) (infrastructure.UserFilter, error) {
	roleNames := make([]int32, 0, len(cond.Roles))

	for _, r := range cond.Roles {
		n, err := roleToName(r)
		if err != nil {
			return infrastructure.UserFilter{}, apperror.NewInternal(err)
		}

		roleNames = append(roleNames, n)
	}

	return infrastructure.UserFilter{
		IDs:                 cond.IDs,
		RoleNames:           roleNames,
		HighSchoolIDs:       cond.HighSchoolIDs,
		GradeIDs:            cond.GradeIDs,
		SchoolClassID:       cond.SchoolClassID,
		InvitationCompleted: cond.InvitationCompleted,
		ExcludeIDs:          cond.ExcludeIDs,
		IncludeDeactivated:  cond.Deactivated == IncludeDeactivated,
	}, nil
}
