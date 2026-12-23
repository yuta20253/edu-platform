// Package application は profile Context の共通の型・Store・他Contextへの依存を持ちます。
//
// model.go は、プロフィールの更新で読み書きする users・user_personal_infos の GORM モデルと、
// そのフォーマット検証・プロフィール完了の判定を持ちます。
package application

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// nameKanaMaxLength は、氏名カナの最大文字数（rune数）です。
const nameKanaMaxLength = 100

// 入力の検証で返すエラーです。メッセージは、Rails現行の full_messages と同じです。
var (
	ErrNameBlank          = errors.New("氏名を入力してください")
	ErrNameKanaBlank      = errors.New("氏名カナを入力してください")
	ErrInvalidNameKana    = errors.New("氏名カナはカタカナで入力してください")
	ErrInvalidPhoneNumber = errors.New("電話番号が不正です")
	ErrInvalidGender      = errors.New("性別は一覧にありません")
	ErrAddressNotFound    = errors.New("住所が不正です。")
	ErrBirthdayInFuture   = errors.New("生年月日は未来日付にできません。")
	// ErrNameKanaTooLong は、氏名カナが nameKanaMaxLength 文字を超えたときのエラーです。
	ErrNameKanaTooLong = errors.New("氏名カナは100文字以内で入力してください")
	// ErrHighSchoolBlank は、教員・生徒で高校が未設定のときのエラーです。
	ErrHighSchoolBlank = errors.New("高校を入力してください")
	// ErrGradeBlank は、生徒で学年が未設定のときのエラーです。
	ErrGradeBlank = errors.New("学年を入力してください")
	// ErrSchoolClassGradeMismatch は、学級の学年とユーザーの学年が異なるときのエラーです。
	ErrSchoolClassGradeMismatch = errors.New("学級の学年が一致しません")
)

// phoneNumberPattern は、ASCIIの数字10〜11桁です。Goの \d はASCIIのみで、$ は末尾の改行を許しません。
var phoneNumberPattern = regexp.MustCompile(`^[0-9]{10,11}$`)

// ProfileAccount は、users テーブルのうち、プロフィールの更新が読み書きする列だけを持つモデルです。
// email・パスワード・ロールなど、認証に関する列は持ちません。
// GradeID・SchoolClassID は、学級と学年の一致の検証に使う読み取り専用の列です。
type ProfileAccount struct {
	UserID        uint      `gorm:"column:id;primaryKey"`
	Name          string    `gorm:"column:name"`
	NameKana      string    `gorm:"column:name_kana"`
	AddressID     *uint     `gorm:"column:address_id"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
	GradeID       *uint     `gorm:"column:grade_id;->"`
	SchoolClassID *uint     `gorm:"column:school_class_id;->"`
}

// TableName は、対応するテーブル名を返します。
func (ProfileAccount) TableName() string { return "users" }

// ValidateName は、氏名が空白（半角・全角を含む）を除いて空でないことを検証します。
func (a ProfileAccount) ValidateName() error {
	if isBlank(a.Name) {
		return ErrNameBlank
	}

	return nil
}

// ValidateNameKana は、氏名カナがカタカナ・長音符・中黒・空白だけでできていることを検証します。
// 空白（ノーブレークスペースなどを含む）だけなら ErrNameKanaBlank、
// 空文字または使えない文字を含むなら ErrInvalidNameKana を、この順にすべて返します。
// 半角・全角の空白だけなら ErrNameKanaBlank の1件だけです。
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
func (a ProfileAccount) ValidateNameKanaLength() error {
	if utf8.RuneCountInString(a.NameKana) > nameKanaMaxLength {
		return ErrNameKanaTooLong
	}

	return nil
}

// isBlank は、s が空、または空白だけかを返します。
func isBlank(s string) bool {
	return strings.TrimFunc(s, unicode.IsSpace) == ""
}

// isNameKanaRune は、氏名カナに使える文字かを返します。
// カタカナ・長音符・中黒・ASCIIの空白文字・全角空白です（ノーブレークスペースなどは含みません）。
func isNameKanaRune(r rune) bool {
	switch r {
	case 'ー', '・', '\u3000', ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}

	return unicode.Is(unicode.Katakana, r)
}

// PersonalInfo は、user_personal_infos テーブルのモデルです。
// deleted_at の列は持ちません。このContextは論理削除を行わず、論理削除済みの行も区別せずに扱います。
type PersonalInfo struct {
	ID          uint       `gorm:"column:id;primaryKey"`
	UserID      uint       `gorm:"column:user_id"`
	PhoneNumber *string    `gorm:"column:phone_number"`
	Birthday    *time.Time `gorm:"column:birthday"`
	Gender      Gender     `gorm:"column:gender"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName は、対応するテーブル名を返します。
func (PersonalInfo) TableName() string { return "user_personal_infos" }

// ValidatePhoneNumber は、電話番号が nil・空白だけ（空文字を含む）、またはASCIIの数字10〜11桁であることを検証します。
func (i PersonalInfo) ValidatePhoneNumber() error {
	if i.PhoneNumber == nil || isBlank(*i.PhoneNumber) {
		return nil
	}

	if !phoneNumberPattern.MatchString(*i.PhoneNumber) {
		return ErrInvalidPhoneNumber
	}

	return nil
}

// ValidateGender は、性別が male・female・other のいずれかであることを検証します。
func (i PersonalInfo) ValidateGender() error {
	if _, err := i.Gender.Value(); err != nil {
		return ErrInvalidGender
	}

	return nil
}

// ValidateBirthday は、生年月日が today（日本時間の今日の日付）より後でないことを検証します。
func (i PersonalInfo) ValidateBirthday(today time.Time) error {
	if i.Birthday != nil && dayKey(*i.Birthday) > dayKey(today) {
		return ErrBirthdayInFuture
	}

	return nil
}

// dayKey は、t の年月日（t のタイムゾーンでの暦日）を比較できる整数にします。
func dayKey(t time.Time) int {
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}

// Gender は性別です。DBの列は整数（male=0・female=1・other=2）で、この型が相互に変換します。
type Gender string

// 性別の値です。
const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
	GenderOther  Gender = "other"
)

// Value は、DBへ書き込む整数を返します。3値以外はエラーです。
func (g Gender) Value() (driver.Value, error) {
	switch g {
	case GenderMale:
		return int64(0), nil
	case GenderFemale:
		return int64(1), nil
	case GenderOther:
		return int64(2), nil
	}

	return nil, fmt.Errorf("性別%qはDBに書き込めません", string(g))
}

// Scan は、DBから読んだ整数を性別へ変換します。NULLは空文字になります。
func (g *Gender) Scan(src any) error {
	var n int64

	switch v := src.(type) {
	case nil:
		*g = ""

		return nil
	case int64:
		n = v
	case []byte:
		parsed, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("性別の値%qを整数として読めません: %w", v, err)
		}
		n = parsed
	default:
		return fmt.Errorf("性別の値の型%Tを読めません", src)
	}

	switch n {
	case 0:
		*g = GenderMale
	case 1:
		*g = GenderFemale
	case 2:
		*g = GenderOther
	default:
		return fmt.Errorf("性別の値%dは範囲外です", n)
	}

	return nil
}

// ProfileCompletionStatus は、プロフィールの登録が完了しているかを表す導出値です。
type ProfileCompletionStatus struct {
	Completed bool
}

// EvaluateProfileCompletion は、住所・電話番号・生年月日・性別がすべて登録されているかを判定します。
// info が nil（個人情報が未登録）の場合は、完了していません。
func EvaluateProfileCompletion(account ProfileAccount, info *PersonalInfo) ProfileCompletionStatus {
	if info == nil {
		return ProfileCompletionStatus{}
	}

	completed := account.AddressID != nil &&
		info.PhoneNumber != nil && *info.PhoneNumber != "" &&
		info.Birthday != nil &&
		info.Gender != ""

	return ProfileCompletionStatus{Completed: completed}
}

// UserRuleFacts は、ユーザーの検証（高校・学年・学級）の判定に使う事実です。
type UserRuleFacts struct {
	// Role は user_roles の名前（student・teacher・admin）です。
	Role string
	// HasHighSchool・HasGrade は、更新前のユーザーに高校・学年があるかです。
	HasHighSchool bool
	HasGrade      bool
	// GradeID はユーザーの学年、SchoolClassGradeID はユーザーの学級の学年です。無ければ nil です。
	GradeID            *uint
	SchoolClassGradeID *uint
}

// ValidateUserRules は、Railsの User の検証を、高校→学年→学級の順に返します。
// 教員・生徒は高校、生徒は学年が必要です。学級の学年とユーザーの学年は、ともにあれば一致が必要です。
func ValidateUserRules(f UserRuleFacts) []error {
	var errs []error

	if (f.Role == "teacher" || f.Role == "student") && !f.HasHighSchool {
		errs = append(errs, ErrHighSchoolBlank)
	}

	if f.Role == "student" && !f.HasGrade {
		errs = append(errs, ErrGradeBlank)
	}

	if f.GradeID != nil && f.SchoolClassGradeID != nil && *f.GradeID != *f.SchoolClassGradeID {
		errs = append(errs, ErrSchoolClassGradeMismatch)
	}

	return errs
}

// ProfileValidationError は、失敗した検証を順に集めた422のエラーです。
type ProfileValidationError struct {
	errs []error
}

// NewProfileValidationError は、errs を集めた ProfileValidationError を返します。
func NewProfileValidationError(errs []error) *ProfileValidationError {
	return &ProfileValidationError{errs: errs}
}

// Error は、メッセージを順に「、」で連ねた文字列を返します。
func (e *ProfileValidationError) Error() string {
	return strings.Join(e.Messages(), "、")
}

// Messages は、集めたエラーのメッセージを集めた順に返します。
func (e *ProfileValidationError) Messages() []string {
	msgs := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		msgs = append(msgs, err.Error())
	}

	return msgs
}

// Unwrap は、集めたエラーを返します。errors.Is で個々のエラーを判定できます。
func (e *ProfileValidationError) Unwrap() []error { return e.errs }

// StatusCode は422を返します。
func (e *ProfileValidationError) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (e *ProfileValidationError) LogLevel() slog.Level { return slog.LevelInfo }
