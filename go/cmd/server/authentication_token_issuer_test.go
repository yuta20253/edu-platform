package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// fakeSetupTokenIssuer は、呼び出されたアカウントIDを記録し、用意した結果を返します。
type fakeSetupTokenIssuer struct {
	token      string
	err        error
	accountIDs []uint
}

func (f *fakeSetupTokenIssuer) IssuePasswordSetupToken(
	_ context.Context, accountID uint,
) (string, error) {
	f.accountIDs = append(f.accountIDs, accountID)

	return f.token, f.err
}

func TestTokenIssuer(t *testing.T) {
	t.Run("生のトークンを返す", func(t *testing.T) {
		fake := &fakeSetupTokenIssuer{token: "raw-token"}

		got, err := (&tokenIssuer{issuer: fake}).IssueInvitationToken(context.Background(), 7)

		if err != nil || got != "raw-token" {
			t.Errorf("IssueInvitationToken() = %q, %v, want raw-token", got, err)
		}

		if !reflect.DeepEqual(fake.accountIDs, []uint{7}) {
			t.Errorf("呼び出しの accountID = %v, want [7]", fake.accountIDs)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		failure := errors.New("db error")
		issuer := &tokenIssuer{issuer: &fakeSetupTokenIssuer{token: "raw-token", err: failure}}

		got, err := issuer.IssueInvitationToken(context.Background(), 7)

		if got != "" || !errors.Is(err, failure) {
			t.Errorf("IssueInvitationToken() = %q, %v, want 空, %v", got, err, failure)
		}
	})
}
