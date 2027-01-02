package entity

import (
	"errors"
	"strings"
	"unicode/utf8"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

// maxNameKanaLength は、氏名カナの文字数の上限です。
const maxNameKanaLength = 100

var (
	errTargetIDRequired  = errors.New("統合先アカウントのIDは0を指定できません")
	errCandidateRequired = errors.New("統合元アカウントがありません")
)

// TargetAccountParams は、TargetAccount を再構築する値です。
type TargetAccountParams struct {
	ID            uint
	HighSchoolID  *uint
	GradeID       *uint
	SchoolClassID *uint
	// HasStudentNumber は生徒番号を持つかです。値の形式は問いません。
	HasStudentNumber bool
	Name             string
	NameKana         string
	HasUserRole      bool
}

// TargetAccount は、統合先となるログイン中のアカウントです。
type TargetAccount struct {
	id               uint
	highSchoolID     *uint
	gradeID          *uint
	schoolClassID    *uint
	hasStudentNumber bool
	// studentNumber は統合でコピーした生徒番号です。再構築した時点では nil です。
	studentNumber *valueobject.StudentNumber
	name          string
	nameKana      string
	hasUserRole   bool
}

// NewTargetAccount は、保存された値から TargetAccount を返します。
func NewTargetAccount(params TargetAccountParams) (*TargetAccount, error) {
	if params.ID == 0 {
		return nil, errTargetIDRequired
	}

	return &TargetAccount{
		id:               params.ID,
		highSchoolID:     params.HighSchoolID,
		gradeID:          params.GradeID,
		schoolClassID:    params.SchoolClassID,
		hasStudentNumber: params.HasStudentNumber,
		name:             params.Name,
		nameKana:         params.NameKana,
		hasUserRole:      params.HasUserRole,
	}, nil
}

// ID は、アカウントの識別子を返します。
//
// 戻り値:
//   - uint: 識別子
func (t *TargetAccount) ID() uint {
	return t.id
}

// HighSchoolID は、所属高校の識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (t *TargetAccount) HighSchoolID() *uint {
	return t.highSchoolID
}

// GradeID は、学年の識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (t *TargetAccount) GradeID() *uint {
	return t.gradeID
}

// SchoolClassID は、クラスの識別子を返します。
//
// 戻り値:
//   - *uint: 識別子。未設定なら nil
func (t *TargetAccount) SchoolClassID() *uint {
	return t.schoolClassID
}

// StudentNumber は、統合でコピーした生徒番号を返します。
//
// 戻り値:
//   - *valueobject.StudentNumber: 生徒番号。コピーしていなければ nil
func (t *TargetAccount) StudentNumber() *valueobject.StudentNumber {
	return t.studentNumber
}

// HasStudentNumber は、生徒番号を持つかを返します。
//
// 戻り値:
//   - bool: 持てば真
func (t *TargetAccount) HasStudentNumber() bool {
	return t.hasStudentNumber
}

// ApplyMergedRegistration は、統合元の学籍情報で自身の学籍情報を上書きします。
//
// 引数:
//   - candidate: 統合元のアカウント
//
// 戻り値:
//   - error: candidate が nil の場合の失敗
func (t *TargetAccount) ApplyMergedRegistration(candidate *MergeCandidateAccount) error {
	if candidate == nil {
		return errCandidateRequired
	}

	studentNumber := candidate.StudentNumber()
	t.highSchoolID = candidate.HighSchoolID()
	t.gradeID = candidate.GradeID()
	t.schoolClassID = candidate.SchoolClassID()
	t.studentNumber = &studentNumber
	t.hasStudentNumber = true

	return nil
}

// ValidateRegistration は、アカウントを更新できる状態かを検証します。
//
// 概要:
// 違反があっても打ち切らず、すべて集めます。
// クラスと学年の整合は、両方が分かる場合だけ確かめます。
//
// 引数:
//   - classGradeID: クラスが属する学年の識別子。クラスが無ければ nil
//
// 戻り値:
//   - []error: 違反の一覧。無ければ空
//
// エラー:
//   - domainerrors.ErrNameBlank: 氏名が空
//   - domainerrors.ErrNameKanaBlank: 氏名カナが空
//   - domainerrors.ErrNameKanaTooLong: 氏名カナが100文字を超える
//   - domainerrors.ErrUserRoleBlank: ロールが未設定
//   - domainerrors.ErrHighSchoolBlank: 高校が未設定
//   - domainerrors.ErrGradeBlank: 学年が未設定
//   - domainerrors.ErrSchoolClassGradeMismatch: クラスの学年が学年と異なる
func (t *TargetAccount) ValidateRegistration(classGradeID *uint) []error {
	var violations []error

	if strings.TrimSpace(t.name) == "" {
		violations = append(violations, domainerrors.ErrNameBlank)
	}
	if strings.TrimSpace(t.nameKana) == "" {
		violations = append(violations, domainerrors.ErrNameKanaBlank)
	}
	if utf8.RuneCountInString(t.nameKana) > maxNameKanaLength {
		violations = append(violations, domainerrors.ErrNameKanaTooLong)
	}
	if !t.hasUserRole {
		violations = append(violations, domainerrors.ErrUserRoleBlank)
	}
	if t.highSchoolID == nil {
		violations = append(violations, domainerrors.ErrHighSchoolBlank)
	}
	if t.gradeID == nil {
		violations = append(violations, domainerrors.ErrGradeBlank)
	}
	if classGradeID != nil && t.gradeID != nil && *classGradeID != *t.gradeID {
		violations = append(violations, domainerrors.ErrSchoolClassGradeMismatch)
	}

	return violations
}
