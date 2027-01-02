package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

func TestAccountLinkEligibility(t *testing.T) {
	tests := []struct {
		name                 string
		alreadyUsed          bool
		highSchoolMismatched bool
		hasUsageData         bool
		wantEligible         bool
	}{
		{name: "違反なし", wantEligible: true},
		{name: "利用開始済み", alreadyUsed: true},
		{name: "所属高校が違う", highSchoolMismatched: true},
		{name: "利用データがある", hasUsageData: true},
		{name: "すべて違反", alreadyUsed: true, highSchoolMismatched: true, hasUsageData: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueobject.NewAccountLinkEligibility(
				tt.alreadyUsed, tt.highSchoolMismatched, tt.hasUsageData)

			if got.IsEligible() != tt.wantEligible {
				t.Errorf("IsEligible() = %v, want %v", got.IsEligible(), tt.wantEligible)
			}
			if got.IsAlreadyUsed() != tt.alreadyUsed ||
				got.IsHighSchoolMismatched() != tt.highSchoolMismatched ||
				got.HasUsageData() != tt.hasUsageData {
				t.Errorf("各条件 = %+v", got)
			}
		})
	}
}
