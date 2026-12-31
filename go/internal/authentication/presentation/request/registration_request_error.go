package request

import (
	"log/slog"
	"net/http"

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

// FieldError.Field の値です（JSONのキーと同じ）。
const (
	fieldPasswordConfirmation = "password_confirmation"
	fieldUserRoleName         = "user_role_name"
	fieldName                 = "name"
	fieldNameKana             = "name_kana"
	fieldStudentNumber        = "student_number"
)

// missingUserError は、user キーが無いときの400のエラーです。
type missingUserError struct{}

// StatusCode は400を返します。
func (missingUserError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (missingUserError) LogLevel() slog.Level { return slog.LevelInfo }

func (missingUserError) Error() string { return missingUserMessage }

// signUpValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type signUpValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
//
// 戻り値:
//   - []string: 文言の一覧
func (e *signUpValidationError) Messages() []string { return e.messages }

func newSignUpValidationError(fields []apperror.FieldError) *signUpValidationError {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, field.Message)
	}

	return &signUpValidationError{ValidationError: apperror.NewValidation(fields), messages: messages}
}
