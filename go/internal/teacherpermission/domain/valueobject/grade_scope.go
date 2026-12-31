// Package valueobject は teacher-permission Context の Value Object を定義します。
package valueobject

import (
	"fmt"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
)

const (
	gradeScopeOwnGrade  = "own_grade"
	gradeScopeAllGrades = "all_grades"
)

// GradeScope は教員が閲覧できる学年の範囲です。APIの入出力と同じ文字列で保持します。
// 永続化される整数との対応付けはInfrastructure層が行います。
type GradeScope struct {
	value string
}

// NewGradeScope は own_grade・all_grades のいずれかから GradeScope を生成します。
// それ以外は ErrInvalidGradeScope を返します。
func NewGradeScope(raw string) (GradeScope, error) {
	switch raw {
	case gradeScopeOwnGrade, gradeScopeAllGrades:
		return GradeScope{value: raw}, nil
	default:
		return GradeScope{}, fmt.Errorf("grade_scope=%q: %w", raw, domainerrors.ErrInvalidGradeScope)
	}
}

// String は own_grade または all_grades を返します。
func (g GradeScope) String() string {
	return g.value
}

// IsAllGrades は、全学年を閲覧できる範囲かを返します。
//
// 戻り値:
//   - bool: 全学年なら真
func (g GradeScope) IsAllGrades() bool {
	return g.value == gradeScopeAllGrades
}
