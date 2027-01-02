// Package valueobject は account-linking Context の Value Object を定義します。
package valueobject

import (
	"regexp"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
)

// studentNumberPattern は、英大文字・数字の組をハイフンで区切った形式です。
var studentNumberPattern = regexp.MustCompile(`^[A-Z0-9]+-[A-Z0-9]+$`)

// StudentNumber は生徒番号です。
type StudentNumber struct {
	value string
}

// NewStudentNumber は、書式を検証した StudentNumber を返します。
func NewStudentNumber(raw string) (StudentNumber, error) {
	if !studentNumberPattern.MatchString(raw) {
		return StudentNumber{}, domainerrors.ErrInvalidStudentNumberFormat
	}

	return StudentNumber{value: raw}, nil
}

// String は生徒番号の文字列を返します。
func (s StudentNumber) String() string {
	return s.value
}
