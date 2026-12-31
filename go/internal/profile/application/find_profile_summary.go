package application

import (
	"context"
	"fmt"
)

// FindProfileSummary は、ユーザーのプロフィールの概要を返します。
//
// 概要:
// 氏名・氏名カナ・個人情報・住所と、プロフィールの登録が完了しているかを返します。
// 認可は行いません。呼び出し元が認証済みのユーザーの userID を渡します。
// 住所が見つからない場合は、Address を nil にして返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accounts: ユーザーの Store
//   - infos: 個人情報の Store
//   - addresses: 住所の参照
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - ProfileSummary: プロフィールの概要
//   - error: 失敗の内容
//
// エラー:
//   - gorm.ErrRecordNotFound を含むエラー: ユーザーが存在しない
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

// findAddress は、住所IDが指定されていれば住所を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - addresses: 住所の参照
//   - id: 住所の識別子
//
// 戻り値:
//   - *AddressView: 住所。未指定か見つからない場合は nil
//   - error: 失敗の内容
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
