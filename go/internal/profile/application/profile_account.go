// Package application は profile Context の共通の型・Store・他Contextへの依存を持ちます。
//
// プロフィールの更新で読み書きする users・user_personal_infos の GORM モデルと、
// そのフォーマット検証・プロフィール完了の判定を持ちます。
package application

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// nameKanaMaxLength は、氏名カナの最大文字数（rune数）です。
const nameKanaMaxLength = 100

// ProfileAccount は、users テーブルのうち、プロフィールの更新が読み書きする列だけを持つモデルです。
// email・パスワード・ロールなど、認証に関する列は持ちません。
// HighSchoolID・GradeID・SchoolClassID は、高校・学年の設定と、学級と学年の一致の検証に使う
// 読み取り専用の列です（これらの事実は、他Contextの結果ではなく、この行から読みます）。
// users は deleted_at の列を持ちますが、このモデルは持ちません。このContextは削除を行わず、
// 削除は認証側の責務です。論理削除済みの行も区別せずに扱います。
type ProfileAccount struct {
	UserID        uint      `gorm:"column:id;primaryKey"`
	Name          string    `gorm:"column:name"`
	NameKana      string    `gorm:"column:name_kana"`
	AddressID     *uint     `gorm:"column:address_id"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
	HighSchoolID  *uint     `gorm:"column:high_school_id;->"`
	GradeID       *uint     `gorm:"column:grade_id;->"`
	SchoolClassID *uint     `gorm:"column:school_class_id;->"`
}

// TableName は、対応するテーブル名を返します。
func (ProfileAccount) TableName() string { return "users" }

// ValidateName は、氏名が空白（半角・全角を含む）を除いて空でないことを検証します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrNameBlank: 空か空白だけ
func (a ProfileAccount) ValidateName() error {
	if isBlank(a.Name) {
		return ErrNameBlank
	}

	return nil
}

// ValidateNameKana は、氏名カナがカタカナ・長音符・中黒・空白だけでできていることを検証します。
//
// 概要:
// 失敗は ErrNameKanaBlank、ErrInvalidNameKana の順にすべて返します。
// 半角・全角の空白だけなら ErrNameKanaBlank の1件だけです。
//
// 戻り値:
//   - []error: 失敗の一覧
//
// エラー:
//   - ErrNameKanaBlank: 空か空白（ノーブレークスペースなどを含む）だけ
//   - ErrInvalidNameKana: 空文字または使えない文字を含む
func (a ProfileAccount) ValidateNameKana() []error {
	var errs []error

	if isBlank(a.NameKana) {
		errs = append(errs, ErrNameKanaBlank)
	}

	hasInvalidRune := strings.ContainsFunc(a.NameKana, func(r rune) bool { return !isNameKanaRune(r) })
	if a.NameKana == "" || hasInvalidRune {
		errs = append(errs, ErrInvalidNameKana)
	}

	return errs
}

// ValidateNameKanaLength は、氏名カナが100文字（rune数）以内であることを検証します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrNameKanaTooLong: 100文字を超える
func (a ProfileAccount) ValidateNameKanaLength() error {
	if utf8.RuneCountInString(a.NameKana) > nameKanaMaxLength {
		return ErrNameKanaTooLong
	}

	return nil
}

// isBlank は、s が空、または空白だけかを返します。
//
// 引数:
//   - s: 文字列
//
// 戻り値:
//   - bool: 空か空白だけなら真
func isBlank(s string) bool {
	return strings.TrimFunc(s, unicode.IsSpace) == ""
}

// isNameKanaRune は、氏名カナに使える文字かを返します。
//
// 概要:
// カタカナ・長音符・中黒・ASCIIの空白文字・全角空白です（ノーブレークスペースなどは含みません）。
//
// 引数:
//   - r: 文字
//
// 戻り値:
//   - bool: 使えるなら真
func isNameKanaRune(r rune) bool {
	switch r {
	case 'ー', '・', '\u3000', ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}

	return unicode.Is(unicode.Katakana, r)
}
