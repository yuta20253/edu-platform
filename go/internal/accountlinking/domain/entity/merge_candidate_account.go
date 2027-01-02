// Package entity は account-linking Context の Entity を定義します。
package entity

import (
	"errors"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

var (
	errCandidateIDRequired    = errors.New("統合元アカウントのIDは0を指定できません")
	errCandidateAlreadyMerged = errors.New("統合元アカウントは削除済みです")
)

// MergeCandidateAccount は、統合元の候補となるアカウントです。
type MergeCandidateAccount struct {
	id                    uint
	highSchoolID          *uint
	gradeID               *uint
	schoolClassID         *uint
	studentNumber         valueobject.StudentNumber
	passwordResetRequired bool
	deletedAt             *time.Time
}

// NewMergeCandidateAccount は、保存された値から MergeCandidateAccount を返します。
func NewMergeCandidateAccount(
	id uint,
	highSchoolID, gradeID, schoolClassID *uint,
	studentNumber valueobject.StudentNumber,
	passwordResetRequired bool,
	deletedAt *time.Time,
) (*MergeCandidateAccount, error) {
	if id == 0 {
		return nil, errCandidateIDRequired
	}

	return &MergeCandidateAccount{
		id:                    id,
		highSchoolID:          highSchoolID,
		gradeID:               gradeID,
		schoolClassID:         schoolClassID,
		studentNumber:         studentNumber,
		passwordResetRequired: passwordResetRequired,
		deletedAt:             deletedAt,
	}, nil
}

// ID は、アカウントの識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (m *MergeCandidateAccount) ID() uint {
	return m.id
}

// HighSchoolID は、所属高校の識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (m *MergeCandidateAccount) HighSchoolID() *uint {
	return m.highSchoolID
}

// GradeID は、学年の識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (m *MergeCandidateAccount) GradeID() *uint {
	return m.gradeID
}

// SchoolClassID は、クラスの識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (m *MergeCandidateAccount) SchoolClassID() *uint {
	return m.schoolClassID
}

// StudentNumber は、生徒番号を返します。
//
// 戻り値:
//   - valueobject.StudentNumber: 生徒番号
func (m *MergeCandidateAccount) StudentNumber() valueobject.StudentNumber {
	return m.studentNumber
}

// IsUnused は、未利用のアカウントかを返します。
//
// 戻り値:
//   - bool: パスワードの再設定が必要で、削除されていなければ真
func (m *MergeCandidateAccount) IsUnused() bool {
	return m.passwordResetRequired && m.deletedAt == nil
}

// MarkMerged は、統合済みとして削除日時を設定します。
//
// 引数:
//   - now: 現在の日時
//
// 戻り値:
//   - error: 削除済みの場合の失敗
func (m *MergeCandidateAccount) MarkMerged(now time.Time) error {
	if m.deletedAt != nil {
		return errCandidateAlreadyMerged
	}
	m.deletedAt = &now

	return nil
}
