package service

import (
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// ProvisionalAccountActivationPolicy は、生徒コードに一致する仮アカウントを有効化してよいかを判定します。
type ProvisionalAccountActivationPolicy struct{}

// Authorize は、account を有効化してよいかを判定します。
//
// 概要:
// 学校の照合を有効化済みの判定より先に行い、他校の生徒コードの有効化状態を推測させません。
//
// 引数:
//   - account: 仮アカウント。該当が無ければ nil
//   - studentNumber: 生徒コード
//   - highSchoolID: 選択された高校の識別子
//   - highSchoolSchoolCode: 選択された高校の学校コード
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrProvisionalAccountNotFound: account が nil（該当する仮アカウントが無い）
//   - ErrStudentNumberSchoolMismatch: 学校コードか所属高校が違う（所属高校の未設定を含む）
//   - ErrProvisionalAccountAlreadyActivated: 仮登録でない（有効化済み）
//   - ErrAccountRoleMissing: ロールが無い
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
