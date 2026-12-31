package valueobject

import (
	"errors"
	"strings"
)

// studentNumberSeparator は学校コードとコード本体の区切り文字です。
const studentNumberSeparator = "-"

// StudentNumber は「学校コード-コード本体」の形式の生徒コードです。
type StudentNumber struct {
	schoolCode string
	body       string
}

// NewStudentNumber は「学校コード-コード本体」のハイフン区切り形式であり、
// 学校コード・コード本体とも英大文字・数字のみであることを検証します。
// 形式不正はセンチネルエラーにせず、通常のerrorとして返します。
func NewStudentNumber(raw string) (StudentNumber, error) {
	schoolCode, body, found := strings.Cut(raw, studentNumberSeparator)
	if !found || !isUpperAlnum(schoolCode) || !isUpperAlnum(body) {
		return StudentNumber{}, errors.New("生徒コードの形式が正しくありません")
	}

	return StudentNumber{schoolCode: schoolCode, body: body}, nil
}

// isUpperAlnum は、s が1文字以上の英大文字・数字のみで構成されているかを返します。
//
// 引数:
//   - s: 文字列
//
// 戻り値:
//   - bool: 満たせば真
func isUpperAlnum(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}

	return true
}

// SchoolCode は、学校コードを返します。
//
// 戻り値:
//   - string: 学校コード
func (s StudentNumber) SchoolCode() string {
	return s.schoolCode
}

// String は「学校コード-コード本体」の文字列を返します。
func (s StudentNumber) String() string {
	return s.schoolCode + studentNumberSeparator + s.body
}

// MatchesSchoolCode は、学校コードが一致するかを返します。
//
// 引数:
//   - schoolCode: 学校コード
//
// 戻り値:
//   - bool: 一致すれば真
func (s StudentNumber) MatchesSchoolCode(schoolCode string) bool {
	return s.schoolCode == schoolCode
}
