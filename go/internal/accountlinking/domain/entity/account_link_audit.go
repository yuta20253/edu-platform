package entity

import (
	"errors"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

var errAuditIDRequired = errors.New("監査ログの利用者・高校・学年のIDは0を指定できません")

// AccountLinkAuditParams は、AccountLinkAudit を生成する値です。
type AccountLinkAuditParams struct {
	UserID        uint
	MergedUserID  uint
	StudentNumber valueobject.StudentNumber
	HighSchoolID  uint
	GradeID       uint
	SchoolClassID *uint
	Result        valueobject.AccountLinkResult
	CreatedAt     time.Time
}

// AccountLinkAudit は、連携の試行の記録です。追記だけを行い、生成後は変更しません。
type AccountLinkAudit struct {
	id            uint
	userID        uint
	mergedUserID  uint
	studentNumber valueobject.StudentNumber
	highSchoolID  uint
	gradeID       uint
	schoolClassID *uint
	result        valueobject.AccountLinkResult
	createdAt     time.Time
}

// NewAccountLinkAudit は、新しい AccountLinkAudit を返します。
func NewAccountLinkAudit(params AccountLinkAuditParams) (*AccountLinkAudit, error) {
	if params.UserID == 0 || params.MergedUserID == 0 ||
		params.HighSchoolID == 0 || params.GradeID == 0 {
		return nil, errAuditIDRequired
	}

	return &AccountLinkAudit{
		userID:        params.UserID,
		mergedUserID:  params.MergedUserID,
		studentNumber: params.StudentNumber,
		highSchoolID:  params.HighSchoolID,
		gradeID:       params.GradeID,
		schoolClassID: params.SchoolClassID,
		result:        params.Result,
		createdAt:     params.CreatedAt,
	}, nil
}

// ID は、監査ログの識別子を返します。
//
// 戻り値:
//   - uint: 識別子。保存前は0
func (a *AccountLinkAudit) ID() uint {
	return a.id
}

// UserID は、試行した利用者の識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (a *AccountLinkAudit) UserID() uint {
	return a.userID
}

// MergedUserID は、統合元の利用者の識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (a *AccountLinkAudit) MergedUserID() uint {
	return a.mergedUserID
}

// StudentNumber は、試行で指定された生徒番号を返します。
//
// 戻り値:
//   - valueobject.StudentNumber: 生徒番号
func (a *AccountLinkAudit) StudentNumber() valueobject.StudentNumber {
	return a.studentNumber
}

// HighSchoolID は、統合元の高校の識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (a *AccountLinkAudit) HighSchoolID() uint {
	return a.highSchoolID
}

// GradeID は、統合元の学年の識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (a *AccountLinkAudit) GradeID() uint {
	return a.gradeID
}

// SchoolClassID は、統合元のクラスの識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (a *AccountLinkAudit) SchoolClassID() *uint {
	return a.schoolClassID
}

// Result は、試行の結果を返します。
//
// 戻り値:
//   - valueobject.AccountLinkResult: 結果
func (a *AccountLinkAudit) Result() valueobject.AccountLinkResult {
	return a.result
}

// CreatedAt は、試行の日時を返します。
//
// 戻り値:
//   - time.Time: 日時
func (a *AccountLinkAudit) CreatedAt() time.Time {
	return a.createdAt
}
