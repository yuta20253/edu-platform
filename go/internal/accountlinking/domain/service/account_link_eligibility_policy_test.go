package service_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func uintPtr(v uint) *uint { return &v }

func TestAccountLinkEligibilityPolicy_Judge(t *testing.T) {
	tests := []struct {
		name                     string
		passwordResetRequired    bool
		candidateSchool          *uint
		targetSchool             *uint
		hasUsageData             bool
		wantAlreadyUsed          bool
		wantHighSchoolMismatched bool
	}{
		{
			name: "違反なし", passwordResetRequired: true,
			candidateSchool: uintPtr(1), targetSchool: uintPtr(1),
		},
		{
			name:            "利用開始済み",
			candidateSchool: uintPtr(1), targetSchool: uintPtr(1), wantAlreadyUsed: true,
		},
		{
			name: "所属高校が違う", passwordResetRequired: true,
			candidateSchool: uintPtr(1), targetSchool: uintPtr(2), wantHighSchoolMismatched: true,
		},
		{
			name: "統合元だけ高校が未設定", passwordResetRequired: true,
			targetSchool: uintPtr(1), wantHighSchoolMismatched: true,
		},
		{
			name: "統合先だけ高校が未設定", passwordResetRequired: true,
			candidateSchool: uintPtr(1), wantHighSchoolMismatched: true,
		},
		{name: "両方の高校が未設定は一致", passwordResetRequired: true},
		{
			name: "利用データがある", passwordResetRequired: true,
			candidateSchool: uintPtr(1), targetSchool: uintPtr(1), hasUsageData: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate, err := entity.NewMergeCandidateAccount(
				2, tt.candidateSchool, nil, nil, valueobject.StudentNumber{}, tt.passwordResetRequired, nil)
			if err != nil {
				t.Fatalf("NewMergeCandidateAccount() error = %v", err)
			}
			target, err := entity.NewTargetAccount(
				entity.TargetAccountParams{ID: 1, HighSchoolID: tt.targetSchool})
			if err != nil {
				t.Fatalf("NewTargetAccount() error = %v", err)
			}

			got := service.AccountLinkEligibilityPolicy{}.Judge(candidate, target, tt.hasUsageData)

			want := valueobject.NewAccountLinkEligibility(
				tt.wantAlreadyUsed, tt.wantHighSchoolMismatched, tt.hasUsageData)
			if got != want {
				t.Errorf("Judge() = %+v, want %+v", got, want)
			}
		})
	}
}
