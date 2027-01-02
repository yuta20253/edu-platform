// Package service は account-linking Context の Domain Service を定義します。
package service

import (
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

// AccountLinkEligibilityPolicy は、統合元と統合先を比べて適格性を判定します。
type AccountLinkEligibilityPolicy struct{}

// Judge は、統合元を統合先へ統合できるかを判定します。
//
// 概要:
// 利用データの有無は呼び出し側が調べて渡します。
//
// 引数:
//   - candidate: 統合元のアカウント
//   - target: 統合先のアカウント
//   - hasUsageData: 統合元に利用データがあるか
//
// 戻り値:
//   - valueobject.AccountLinkEligibility: 条件ごとの違反の有無
func (p AccountLinkEligibilityPolicy) Judge(
	candidate *entity.MergeCandidateAccount,
	target *entity.TargetAccount,
	hasUsageData bool,
) valueobject.AccountLinkEligibility {
	return valueobject.NewAccountLinkEligibility(
		!candidate.IsUnused(),
		!sameHighSchool(candidate.HighSchoolID(), target.HighSchoolID()),
		hasUsageData,
	)
}

// sameHighSchool は、統合元と統合先の所属高校の識別子が同じかを返します。両方 nil は同じとします。
//
// 引数:
//   - a: 統合元の所属高校の識別子。未設定なら nil
//   - b: 統合先の所属高校の識別子。未設定なら nil
//
// 戻り値:
//   - bool: 同じなら真
func sameHighSchool(a, b *uint) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
