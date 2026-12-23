package application

import (
	"context"
	"fmt"
)

// FindProfileSummary は、ユーザーの氏名・氏名カナ・個人情報・住所と、プロフィールの登録が
// 完了しているかを返します。認可は行いません。呼び出し元が認証済みのユーザーの userID を渡します。
// ユーザーが存在しない場合は、gorm.ErrRecordNotFound を含むエラーを返します。
// 住所が見つからない場合は、Address を nil にして返します。
func FindProfileSummary(
	ctx context.Context,
	accounts *ProfileAccountStore,
	infos *PersonalInfoStore,
	addresses AddressDirectory,
	userID uint,
) (ProfileSummary, error) {
	account, err := accounts.FindByUserID(ctx, userID)
	if err != nil {
		return ProfileSummary{}, err
	}

	info, err := infos.FindByUserID(ctx, userID)
	if err != nil {
		return ProfileSummary{}, err
	}

	address, err := findAddress(ctx, addresses, account.AddressID)
	if err != nil {
		return ProfileSummary{}, err
	}

	summary := ProfileSummary{
		Name:             account.Name,
		NameKana:         account.NameKana,
		Address:          address,
		ProfileCompleted: EvaluateProfileCompletion(*account, info).Completed,
	}

	if info == nil {
		return summary, nil
	}

	summary.PersonalInfoID = &info.ID
	summary.PhoneNumber = info.PhoneNumber
	summary.Birthday = info.Birthday
	if info.Gender != "" {
		gender := string(info.Gender)
		summary.Gender = &gender
	}

	return summary, nil
}

// findAddress は、住所IDが指定されていれば住所を返します。見つからない場合は nil です。
func findAddress(ctx context.Context, addresses AddressDirectory, id *uint) (*AddressView, error) {
	if id == nil {
		return nil, nil
	}

	view, found, err := addresses.FindAddressByID(ctx, *id)
	if err != nil {
		return nil, fmt.Errorf("住所の取得に失敗しました: %w", err)
	}

	if !found {
		return nil, nil
	}

	return &view, nil
}
