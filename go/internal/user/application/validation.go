package application

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

const (
	// maxNameLength は氏名・氏名カナの最大文字数です（users.name・name_kana の limit）。
	maxNameLength = 100
	// maxEmailLength はメールアドレスの最大文字数です（users.email の limit）。
	maxEmailLength = 255
)

// emailPattern はメールアドレスの形式です（@ の前後が空白と @ 以外の1文字以上）。
var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)

// normalizeEmail は前後の空白を除去し小文字化します。
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateNameLength(v *validationErrors, field, value string) {
	if utf8.RuneCountInString(value) > maxNameLength {
		v.add(field, msgTooLong)
	}
}

// validateEmail は正規化済みのメールアドレスを検証します。空なら required のみ、
// 空でなければ形式・文字数・使用済み（論理削除済みを含む）を打ち切らずに検証します。
func (s *Service) validateEmail(ctx context.Context, v *validationErrors, email string) error {
	if email == "" {
		v.add(fieldEmail, msgRequired)
		return nil
	}

	if !emailPattern.MatchString(email) {
		v.add(fieldEmail, msgInvalid)
	}

	if utf8.RuneCountInString(email) > maxEmailLength {
		v.add(fieldEmail, msgTooLong)
	}

	_, found, err := infrastructure.FindUserByEmail(ctx, s.db, email)
	if err != nil {
		return apperror.NewInternal(err)
	}

	if found {
		v.add(fieldEmail, msgTaken)
	}

	return nil
}
