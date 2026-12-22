package service

import (
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// ProvisionalAccountActivationPolicy は、生徒コードに一致する仮アカウントを有効化してよいかを判定します。
type ProvisionalAccountActivationPolicy struct{}

// Authorize は、account を有効化してよいかを判定し、よければ nil を返します。
//   - account が nil（該当する仮アカウントが無い）なら ErrProvisionalAccountNotFound
//   - 生徒コードの学校コードが highSchoolSchoolCode と違う、または account の所属高校が
//     highSchoolID と違う（未設定を含む）なら ErrStudentNumberSchoolMismatch
//   - account が仮登録でない（有効化済み）なら ErrProvisionalAccountAlreadyActivated
//   - account にロールが無いなら ErrAccountRoleMissing
//
// 学校の照合を有効化済みの判定より先に行い、他校の生徒コードの有効化状態を推測させません。
func (ProvisionalAccountActivationPolicy) Authorize(
	account *entity.Account,
	studentNumber valueobject.StudentNumber,
	highSchoolID uint,
	highSchoolSchoolCode string,
) error {
	if account == nil {
		return domainerrors.ErrProvisionalAccountNotFound
	}

	if !studentNumber.MatchesSchoolCode(highSchoolSchoolCode) ||
		account.HighSchoolID == nil || *account.HighSchoolID != highSchoolID {
		return domainerrors.ErrStudentNumberSchoolMismatch
	}

	if !account.IsProvisional() {
		return domainerrors.ErrProvisionalAccountAlreadyActivated
	}

	if account.UserRoleID == 0 {
		return domainerrors.ErrAccountRoleMissing
	}

	return nil
}
