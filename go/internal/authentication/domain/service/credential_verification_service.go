// Package service は authentication Context の Domain Service を定義します。
package service

import (
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// CredentialVerificationService はログイン時の資格情報を照合します。
type CredentialVerificationService struct {
	hasher PasswordHasher
}

// NewCredentialVerificationService は CredentialVerificationService を返します。
func NewCredentialVerificationService(hasher PasswordHasher) *CredentialVerificationService {
	return &CredentialVerificationService{hasher: hasher}
}

// Verify は入力されたパスワードと Account のパスワードハッシュを照合します。
// 不一致の場合は ErrInvalidCredentials を返します。ハッシュ照合自体の失敗は別のエラーとして返します。
func (s *CredentialVerificationService) Verify(
	account *entity.Account,
	raw valueobject.RawPassword,
) error {
	ok, err := s.hasher.Verify(account.PasswordHash, raw.String())
	if err != nil {
		return fmt.Errorf("パスワードの照合に失敗しました: %w", err)
	}

	if !ok {
		return domainerrors.ErrInvalidCredentials
	}

	return nil
}
