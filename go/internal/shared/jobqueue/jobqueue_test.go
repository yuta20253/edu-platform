package jobqueue

import (
	"errors"
	"fmt"
	"testing"
)

func TestPermanent(t *testing.T) {
	errCause := errors.New("payload broken")

	tests := []struct {
		name          string
		err           error
		wantPermanent bool
	}{
		{name: "Permanentで包んだエラーはErrPermanentと判別できる", err: Permanent(errCause),
			wantPermanent: true},
		{name: "さらにラップされていても判別できる",
			err: fmt.Errorf("handler: %w", Permanent(errCause)), wantPermanent: true},
		{name: "包んでいないエラーはErrPermanentではない", err: errCause},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, ErrPermanent); got != tt.wantPermanent {
				t.Errorf("errors.Is(err, ErrPermanent) = %v, want %v", got, tt.wantPermanent)
			}

			if !errors.Is(tt.err, errCause) {
				t.Errorf("errors.Is(err, 原因) = false, want true（原因を保持する）")
			}
		})
	}
}
