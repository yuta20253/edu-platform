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
//   - account が仮登録でない（有効化済み）なら ErrProvisionalAccountAlreadyActivated
//   - 生徒コードの学校コードが highSchoolSchoolCode と違う、または account の所属高校が
//     highSchoolID と違う（未設定を含む）なら ErrStudentNumberSchoolMismatch
func (ProvisionalAccountActivationPolicy) Authorize(
	account *entity.Account,
	studentNumber valueobject.StudentNumber,
	highSchoolID uint,
	highSchoolSchoolCode string,
) error {
	if account == nil {
		return domainerrors.ErrProvisionalAccountNotFound
	}

	if !account.IsProvisional() {
		return domainerrors.ErrProvisionalAccountAlreadyActivated
	}

	if !studentNumber.MatchesSchoolCode(highSchoolSchoolCode) ||
		account.HighSchoolID == nil || *account.HighSchoolID != highSchoolID {
		return domainerrors.ErrStudentNumberSchoolMismatch
	}

	return nil
}
