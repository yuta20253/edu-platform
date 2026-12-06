package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
)

func TestUserDetailAssembler_Assemble(t *testing.T) {
	var cases []assemblerCase

	cases = append(cases, accountLinkedCases(t)...)
	cases = append(cases, lookupCases(t)...)
	cases = append(cases, notFoundCases(t)...)
	cases = append(cases, errorCases(t)...)

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			a := usecase.NewUserDetailAssembler(tt.hsDir, tt.gradeDir, tt.profile, tt.teacher)

			got, err := a.Assemble(context.Background(), newAccount(t, 1, 1, tt.opts...), tt.roleName)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Assemble() error = %v, want %v", err, tt.wantErr)
			}

			calls := assemblerCalls{len(tt.hsDir.calls), len(tt.gradeDir.calls), len(tt.profile.calls),
				len(tt.teacher.calls)}
			if calls != tt.wantCalls {
				t.Errorf("calls = %+v, want %+v", calls, tt.wantCalls)
			}

			if err == nil && tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
