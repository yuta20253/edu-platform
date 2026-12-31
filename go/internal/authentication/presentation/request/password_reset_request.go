package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// パスワード更新の入力エラーのメッセージです。
const (
	missingPasswordResetMessage  = "必須パラメータ「password_reset」がありません"
	resetTokenBlankMessage       = "リセットトークンを入力してください"
	newPasswordBlankMessage      = "新しいパスワードを入力してください"
	newPasswordConfirmBlankText  = "新しいパスワード（確認）を入力してください"
	newPasswordMismatchedMessage = "新しいパスワード（確認）と一致しません"
)

// FieldError.Field の値です（JSONのキーと同じ）。
const fieldResetPasswordToken = "reset_password_token"

// PasswordResetRequestRequest は、パスワード再設定の依頼のリクエスト本文です。
// アカウントの有無が分からないよう、形式も必須も検査しません。
type PasswordResetRequestRequest struct {
	Email string `json:"email"`
}

// VerifyResetTokenRequest は、リセットトークンの検証のリクエスト本文です。
// 未入力は、該当するアカウントが無いものとして扱います。
type VerifyResetTokenRequest struct {
	ResetPasswordToken string `json:"reset_password_token"`
}

// ChangePasswordRequest は、パスワード更新のリクエスト本文です。
// password_reset が無い場合を検出するため、ポインタにします。
type ChangePasswordRequest struct {
	PasswordReset *ChangePasswordParams `json:"password_reset"`
}

// ChangePasswordParams は、password_reset 配下の項目です。
type ChangePasswordParams struct {
	ResetPasswordToken   string `json:"reset_password_token" binding:"required"`
	Password             string `json:"password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required"`
	// confirmationGiven は、password_confirmation が指定された（省略・null でない）かです。
	confirmationGiven bool
}

// errPasswordResetNotObject は、password_reset がオブジェクトでないことを表します。
var errPasswordResetNotObject = errors.New("password_reset がオブジェクトではありません")

// UnmarshalJSON は、項目を読み、確認用パスワードが指定されたかを記録します。
// null の場合は呼ばれません。
func (p *ChangePasswordParams) UnmarshalJSON(data []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return errPasswordResetNotObject
	}

	type plain ChangePasswordParams

	raw := struct {
		*plain
		PasswordConfirmation *string `json:"password_confirmation"`
	}{plain: (*plain)(p)}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if raw.PasswordConfirmation != nil {
		p.PasswordConfirmation, p.confirmationGiven = *raw.PasswordConfirmation, true
	}

	return nil
}

// Validate は、bindErr と入力を検証します。
//
// 概要:
// 空白だけの値は未入力とします。
//
// 引数:
//   - bindErr: ShouldBindJSON の結果。成功なら nil
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 400: password_reset が無い（本文が空・オブジェクトでない場合と、password_reset がオブジェクトでない場合を含む）
//   - 422: 入力に不備がある
func (r ChangePasswordRequest) Validate(bindErr error) error {
	var (
		fieldErrs validator.ValidationErrors
		typeErr   *json.UnmarshalTypeError
	)

	switch {
	case errors.Is(bindErr, errPasswordResetNotObject):
		return missingPasswordResetError{}
	case bindErr == nil, errors.Is(bindErr, io.EOF):
	case errors.As(bindErr, &fieldErrs):
	case errors.As(bindErr, &typeErr) && typeErr.Field == "":
		// 最上位がオブジェクトでない本文は、password_reset が無いものとして下で扱う
	default:
		return newChangePasswordValidationError(
			[]apperror.FieldError{{Message: malformedBodyMessage}},
		)
	}

	if r.PasswordReset == nil {
		return missingPasswordResetError{}
	}

	if fields := r.PasswordReset.inputErrors(); len(fields) > 0 {
		return newChangePasswordValidationError(fields)
	}

	return nil
}

// inputErrors は、未入力と、確認用パスワードの不一致をまとめて返します。
//
// 概要:
// 不一致は、確認用パスワードが指定されている場合だけ判定します。
//
// 戻り値:
//   - []apperror.FieldError: 入力エラーの一覧
func (p ChangePasswordParams) inputErrors() []apperror.FieldError {
	var fields []apperror.FieldError

	add := func(failed bool, field, message string) {
		if failed {
			fields = append(fields, apperror.FieldError{Field: field, Message: message})
		}
	}
	isBlank := func(s string) bool { return strings.TrimSpace(s) == "" }

	add(isBlank(p.ResetPasswordToken), fieldResetPasswordToken, resetTokenBlankMessage)
	add(isBlank(p.Password), fieldPassword, newPasswordBlankMessage)
	add(isBlank(p.PasswordConfirmation), fieldPasswordConfirmation, newPasswordConfirmBlankText)
	add(p.confirmationGiven && p.Password != p.PasswordConfirmation,
		fieldPasswordConfirmation, newPasswordMismatchedMessage)

	return fields
}

// missingPasswordResetError は、password_reset キーが無いときの400のエラーです。
type missingPasswordResetError struct{}

// StatusCode は400を返します。
func (missingPasswordResetError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (missingPasswordResetError) LogLevel() slog.Level { return slog.LevelInfo }

func (missingPasswordResetError) Error() string { return missingPasswordResetMessage }

// changePasswordValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type changePasswordValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
//
// 戻り値:
//   - []string: 文言の一覧
func (e *changePasswordValidationError) Messages() []string { return e.messages }

func newChangePasswordValidationError(
	fields []apperror.FieldError,
) *changePasswordValidationError {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, field.Message)
	}

	return &changePasswordValidationError{
		ValidationError: apperror.NewValidation(fields), messages: messages,
	}
}
