package service_test

import (
	"strconv"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/service"
)

func TestAccountLinkRateLimiter_IsExceeded(t *testing.T) {
	tests := []struct {
		count int
		want  bool
	}{
		{count: 1, want: false},
		{count: 5, want: false},
		{count: 6, want: true},
		{count: 100, want: true},
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.count)+"回目", func(t *testing.T) {
			got := service.AccountLinkRateLimiter{}.IsExceeded(tt.count)

			if got != tt.want {
				t.Errorf("IsExceeded(%d) = %v, want %v", tt.count, got, tt.want)
			}
		})
	}
}
