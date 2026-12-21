package request

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// 新規登録の入力エラーのメッセージです。
const (
	missingUserMessage          = "必須パラメータ「user」がありません"
	malformedBodyMessage        = "リクエストの形式が正しくありません"
	passwordConfirmBlankMessage = "パスワード（確認）を入力してください"
	roleBlankMessage            = "ロールを入力してください"
	nameKanaNotKatakanaMessage  = "氏名カナはカタカナで入力してください"
	studentNumberFormatMessage  = "生徒コードの形式が正しくありません"
	nameTooLongMessage          = "氏名は100文字以内で入力してください"
	nameKanaTooLongMessage      = "氏名カナは100文字以内で入力してください"
	emailTooLongMessage         = "メールアドレスは255文字以内で入力してください"
)

// 項目の文字数（rune 数）の上限です。DBの列の長さに合わせています。
const (
	maxNameLength  = 100
	maxEmailLength = 255
)

// FieldError.Field の値です（JSONのキーと同じ）。
const (
	fieldPasswordConfirmation = "password_confirmation"
	fieldUserRoleName         = "user_role_name"
	fieldName                 = "name"
	fieldNameKana             = "name_kana"
	fieldStudentNumber        = "student_number"
)

// katakanaFormat は、氏名カナの形式です。カタカナ・長音・中黒・空白（半角・全角）だけを許します
// （Rails の NameValidatable::KATAKANA_REGEX と同じ規則）。
// Ruby の \s は垂直タブを含むため、Go の \s に \v を足します。
var katakanaFormat = regexp.MustCompile(`\A[\p{Katakana}ー・\s\v\x{3000}]+\z`)

// studentNumberFormat は、生徒コードの形式です。学校コードとコード本体を、
// 英大文字・数字だけでハイフンでつなぎます。
var studentNumberFormat = regexp.MustCompile(`\A[A-Z0-9]+-[A-Z0-9]+\z`)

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

// missingUserError は、user キーが無いときの400のエラーです。
type missingUserError struct{}

func (missingUserError) Error() string { return missingUserMessage }

// StatusCode は400を返します。
func (missingUserError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (missingUserError) LogLevel() slog.Level { return slog.LevelInfo }

// signUpValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type signUpValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
func (e *signUpValidationError) Messages() []string { return e.messages }

func newSignUpValidationError(fields []apperror.FieldError) *signUpValidationError {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, field.Message)
	}

	return &signUpValidationError{ValidationError: apperror.NewValidation(fields), messages: messages}
}

// Validate は、bindErr（ShouldBindJSON の結果。成功なら nil）と、氏名カナ・生徒コードの形式を検証します。
// user が無い（本文が空・オブジェクトでない場合を含む）ときは400のエラー、
// 入力に不備があるときは422のエラーを返します。
// 氏名カナ・生徒コードは、入力があるとき（空白だけでないとき）だけ形式を検証します。
// JSONとして読めない本文・項目の型の不一致は、1件の入力エラーにします。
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

// formatErrors は、メールアドレス・氏名・氏名カナの文字数の超過と、
// 入力のある氏名カナ・生徒コードの形式の不備を返します。
// 氏名・氏名カナが空のときは、文字数を検証しません。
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

	if p.StudentNumber != nil && strings.TrimSpace(*p.StudentNumber) != "" &&
		!studentNumberFormat.MatchString(*p.StudentNumber) {
		fields = append(fields, apperror.FieldError{
			Field: fieldStudentNumber, Message: studentNumberFormatMessage,
		})
	}

	return fields
}
