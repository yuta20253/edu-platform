package request

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// 項目の文字数（rune 数）の上限です。DBの列の長さに合わせています。
const (
	maxNameLength  = 100
	maxEmailLength = 255
)

// requiredMessages は、binding:"required" に違反した項目の入力エラーです。
var requiredMessages = map[string]apperror.FieldError{
	"Email":                {Field: fieldEmail, Message: emailBlankMessage},
	"Password":             {Field: fieldPassword, Message: passwordBlankMessage},
	"PasswordConfirmation": {Field: fieldPasswordConfirmation, Message: passwordConfirmBlankMessage},
	"UserRoleName":         {Field: fieldUserRoleName, Message: roleBlankMessage},
}

// SignUpRequest は、新規登録のリクエスト本文です。
// user が無い場合を検出するため、ポインタにします（値型の構造体では binding:"required" が検出できません）。
type SignUpRequest struct {
	User *SignUpUserParams `json:"user"`
}

// SignUpUserParams は、新規登録の user 配下の項目です。
// メールアドレスの形式は、UseCase（valueobject.NewEmail）で検証します。
// 高校・学年・生徒コードのロール別の必須判定は、Domain層に委ね、ここでは型と形式だけを見ます。
type SignUpUserParams struct {
	Email                string  `json:"email" binding:"required"`
	Password             string  `json:"password" binding:"required"`
	PasswordConfirmation string  `json:"password_confirmation" binding:"required"`
	Name                 string  `json:"name"`
	NameKana             string  `json:"name_kana"`
	UserRoleName         string  `json:"user_role_name" binding:"required"`
	HighSchoolID         *uint   `json:"high_school_id"`
	GradeID              *uint   `json:"grade_id"`
	StudentNumber        *string `json:"student_number"`
}

// Validate は、bindErr と、氏名カナ・生徒コードの形式を検証します。
//
// 概要:
// 氏名カナ・生徒コード（生徒のみ）は、入力があるとき（空白だけでないとき）だけ形式を検証します。
// JSONとして読めない本文・項目の型の不一致は、1件の入力エラーにします。
//
// 引数:
//   - bindErr: ShouldBindJSON の結果。成功なら nil
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 400: user が無い（本文が空・オブジェクトでない場合を含む）
//   - 422: 入力に不備がある
func (r SignUpRequest) Validate(bindErr error) error {
	var (
		fieldErrs validator.ValidationErrors
		typeErr   *json.UnmarshalTypeError
	)

	switch {
	case bindErr == nil, errors.Is(bindErr, io.EOF):
	case errors.As(bindErr, &fieldErrs):
	case errors.As(bindErr, &typeErr) && typeErr.Field == "":
		// 最上位がオブジェクトでない本文は、user が無いものとして扱う
	default:
		return newSignUpValidationError([]apperror.FieldError{{Message: malformedBodyMessage}})
	}

	if r.User == nil {
		return missingUserError{}
	}

	fields := make([]apperror.FieldError, 0, len(fieldErrs)+2)

	for _, fieldErr := range fieldErrs {
		if message, ok := requiredMessages[fieldErr.StructField()]; ok {
			fields = append(fields, message)
		}
	}

	fields = append(fields, r.User.formatErrors()...)

	if len(fields) == 0 {
		return nil
	}

	return newSignUpValidationError(fields)
}

// formatErrors は、文字数の超過と形式の不備を返します。
//
// 概要:
// メールアドレス・氏名・氏名カナの文字数の超過と、
// 入力のある氏名カナ・生徒コードの形式の不備を返します。
// 氏名・氏名カナが空のときは、文字数を検証しません。
//
// 戻り値:
//   - []apperror.FieldError: 入力エラーの一覧
func (p SignUpUserParams) formatErrors() []apperror.FieldError {
	var fields []apperror.FieldError

	if utf8.RuneCountInString(strings.TrimSpace(p.Email)) > maxEmailLength {
		fields = append(fields, apperror.FieldError{Field: fieldEmail, Message: emailTooLongMessage})
	}

	if utf8.RuneCountInString(p.Name) > maxNameLength {
		fields = append(fields, apperror.FieldError{Field: fieldName, Message: nameTooLongMessage})
	}

	if utf8.RuneCountInString(p.NameKana) > maxNameLength {
		fields = append(fields, apperror.FieldError{
			Field: fieldNameKana, Message: nameKanaTooLongMessage,
		})
	}

	if strings.TrimSpace(p.NameKana) != "" && !katakanaFormat.MatchString(p.NameKana) {
		fields = append(fields, apperror.FieldError{
			Field: fieldNameKana, Message: nameKanaNotKatakanaMessage,
		})
	}

	// 生徒コードを使うのは生徒だけなので、Rails 現行と同じく生徒のときだけ形式を検証する
	if p.UserRoleName == valueobject.RoleNameStudent && p.StudentNumber != nil &&
		strings.TrimSpace(*p.StudentNumber) != "" {
		if _, err := valueobject.NewStudentNumber(*p.StudentNumber); err != nil {
			fields = append(fields, apperror.FieldError{
				Field: fieldStudentNumber, Message: studentNumberFormatMessage,
			})
		}
	}

	return fields
}

// katakanaFormat は、氏名カナの形式です。カタカナ・長音・中黒・空白（半角・全角）だけを許します
// （Rails の NameValidatable::KATAKANA_REGEX と同じ規則）。
// Ruby の \s は垂直タブを含むため、Go の \s に \v を足します。
var katakanaFormat = regexp.MustCompile(`\A[\p{Katakana}ー・\s\v\x{3000}]+\z`)
