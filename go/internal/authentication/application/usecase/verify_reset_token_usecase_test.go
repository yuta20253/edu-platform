package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

const resetRawToken = "raw-token"

// fakeDigester は service.ResetTokenDigester の偽物です。ダイジェストは "digest:" + 生のトークンです。
type fakeDigester struct{}

func (fakeDigester) Digest(raw string) string { return "digest:" + raw }

// resetAccounts は、パスワードリセットで使う AccountRepository の偽物です。
// 使わない操作は埋め込んだ nil のインターフェースのため、呼ぶと panic します。
type resetAccounts struct {
	repository.AccountRepository

	// account は、各検索が返すアカウントです。nil なら ErrAccountNotFound です。
	account    *entity.Account
	findErr    error
	saveErr    error
	consumeErr error
	// notConsumed が真なら、トークンは先に消費されたものとします。
	notConsumed bool

	findCalls int
	gotEmail  string
	gotID     uint
	gotDigest string
	findInTx  bool

	saveCalls   int
	savedID     uint
	savedDigest string
	savedAt     time.Time
	saveInTx    bool

	consumeCalls     int
	consumedID       uint
	consumedDigest   string
	consumedHash     string
	consumedRequired bool
	consumeInTx      bool
}

func (f *resetAccounts) found() (*entity.Account, error) {
	f.findCalls++

	if f.findErr != nil {
		return nil, f.findErr
	}

	if f.account == nil {
		return nil, domainerrors.ErrAccountNotFound
	}

	return f.account, nil
}

func (f *resetAccounts) FindByID(_ context.Context, id uint) (*entity.Account, error) {
	f.gotID = id

	return f.found()
}

func (f *resetAccounts) FindByEmail(
	_ context.Context, email valueobject.Email,
) (*entity.Account, error) {
	f.gotEmail = email.String()

	return f.found()
}

func (f *resetAccounts) FindByResetToken(
	ctx context.Context, digest string,
) (*entity.Account, error) {
	f.gotDigest = digest
	f.findInTx = inTx(ctx)

	return f.found()
}

func (f *resetAccounts) SaveResetToken(
	ctx context.Context, id uint, digest string, issuedAt time.Time,
) error {
	f.saveCalls++
	f.savedID, f.savedDigest, f.savedAt = id, digest, issuedAt
	f.saveInTx = inTx(ctx)

	return f.saveErr
}

func (f *resetAccounts) UpdatePasswordAndConsumeResetToken(
	ctx context.Context, id uint, digest, hash string, required bool,
) (bool, error) {
	f.consumeCalls++
	f.consumedID, f.consumedDigest, f.consumedHash = id, digest, hash
	f.consumedRequired = required
	f.consumeInTx = inTx(ctx)

	if f.consumeErr != nil {
		return false, f.consumeErr
	}

	return !f.notConsumed, nil
}

func resetPeriod(t *testing.T) valueobject.ResetTokenValidityPeriod {
	t.Helper()

	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	return period
}

// accountWithToken は、age だけ前に発行したトークンを持つ招待待ちのアカウントを返します。
func accountWithToken(t *testing.T, age time.Duration) *entity.Account {
	t.Helper()

	account := newAccount(t, func(in *entity.NewAccountInput) { in.PasswordResetRequired = true })

	err := account.IssuePasswordResetToken("digest:"+resetRawToken, time.Now().Add(-age))
	if err != nil {
		t.Fatalf("IssuePasswordResetToken() error = %v", err)
	}

	return account
}

func verifyToken(t *testing.T, accounts *resetAccounts) (dto.VerifyResetTokenResult, error) {
	t.Helper()

	uc := usecase.NewVerifyResetTokenUseCase(
		accounts, &service.PasswordResetLifecyclePolicy{}, fakeDigester{}, resetPeriod(t),
	)

	return uc.Execute(context.Background(), dto.VerifyResetTokenQuery{
		ResetPasswordToken: resetRawToken,
	})
}

// requireAppError は、err が status の AppError で、文言が message であることを確かめます。
func requireAppError(t *testing.T, err error, status int, message string) {
	t.Helper()

	var appErr apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError", err)
	}

	if appErr.StatusCode() != status || appErr.Error() != message {
		t.Errorf("status=%d message=%q, want %d・%q", appErr.StatusCode(), appErr.Error(), status, message)
	}
}

// requireNotAppError は、err が500になる（AppError でない）エラーで、cause を含むことを確かめます。
func requireNotAppError(t *testing.T, err, cause error) {
	t.Helper()

	var appErr apperror.AppError
	if errors.As(err, &appErr) || !errors.Is(err, cause) {
		t.Errorf("error = %v, want AppError でなく %v を含む", err, cause)
	}
}

func TestVerifyResetToken(t *testing.T) {
	t.Run("有効", func(t *testing.T) {
		accounts := &resetAccounts{account: accountWithToken(t, time.Hour)}

		got, err := verifyToken(t, accounts)
		if err != nil || got.Message != "トークンは有効です。" {
			t.Errorf("Execute() = %+v, %v, want トークンは有効です。", got, err)
		}

		if accounts.gotDigest != "digest:"+resetRawToken {
			t.Errorf("検索したダイジェスト = %q", accounts.gotDigest)
		}
	})

	t.Run("不存在", func(t *testing.T) {
		_, err := verifyToken(t, &resetAccounts{})

		requireAppError(t, err, 404, "ユーザーが見つかりません。")
	})

	t.Run("期限切れ", func(t *testing.T) {
		_, err := verifyToken(t, &resetAccounts{account: accountWithToken(t, 7*time.Hour)})

		requireAppError(t, err, 401, "トークンの有効期限が切れています。")
	})

	t.Run("発行日時が無いトークンは期限切れ", func(t *testing.T) {
		_, err := verifyToken(t, &resetAccounts{account: newAccount(t, nil)})

		requireAppError(t, err, 401, "トークンの有効期限が切れています。")
	})

	t.Run("検索の失敗はそのまま返す", func(t *testing.T) {
		cause := errors.New("db down")

		_, err := verifyToken(t, &resetAccounts{findErr: cause})

		requireNotAppError(t, err, cause)
	})
}
