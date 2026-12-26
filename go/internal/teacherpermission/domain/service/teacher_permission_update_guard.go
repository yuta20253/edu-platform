// Package service は teacher-permission Context の Domain Service を定義します。
package service

import (
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
)

// OperatorKind は更新の操作者の種別です。
type OperatorKind int

// 操作者の種別です。
const (
	OperatorKindTeacher OperatorKind = iota + 1
	OperatorKindAdmin
)

// Operator は更新の操作者です。Permission は操作者が教師の場合の権限で、権限レコードが無ければnilです。
type Operator struct {
	Kind       OperatorKind
	Permission *entity.TeacherPermission
}

// TeacherPermissionUpdateGuard は、権限の更新に課す保護ルールを判定します。
// DBや他Contextには依存せず、判定に要る事実は呼び出し側が引数で渡します。
type TeacherPermissionUpdateGuard struct{}

// AuthorizeOperator は、操作者が更新してよい権限者かを判定します。
// 教師で、権限レコードが無い、または他教員管理権限が無い場合は ErrPermissionDenied です。
// 管理者は判定しません。
func (g TeacherPermissionUpdateGuard) AuthorizeOperator(operator Operator) error {
	if operator.Kind == OperatorKindAdmin {
		return nil
	}

	if operator.Permission == nil || !operator.Permission.CanManageOtherTeachers() {
		return domainerrors.ErrPermissionDenied
	}

	return nil
}

// ProtectTarget は、更新対象が保護対象でないかを判定します。
// 操作者が本人なら ErrSelfUpdateNotAllowed、hasOtherActiveTeacher が偽なら
// ErrLastActiveTeacherProtected です。管理者は判定しません。
// 教師の権限レコードが無い場合は、AuthorizeOperator を通っていないため ErrPermissionDenied とします。
func (g TeacherPermissionUpdateGuard) ProtectTarget(
	operator Operator,
	target *entity.TeacherPermission,
	hasOtherActiveTeacher bool,
) error {
	if operator.Kind == OperatorKindAdmin {
		return nil
	}

	if operator.Permission == nil {
		return domainerrors.ErrPermissionDenied
	}

	if operator.Permission.TeacherID == target.TeacherID {
		return domainerrors.ErrSelfUpdateNotAllowed
	}

	if !hasOtherActiveTeacher {
		return domainerrors.ErrLastActiveTeacherProtected
	}

	return nil
}
