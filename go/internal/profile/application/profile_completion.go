package application

// ProfileCompletionStatus は、プロフィールの登録が完了しているかを表す導出値です。
type ProfileCompletionStatus struct {
	Completed bool
}

// EvaluateProfileCompletion は、住所・電話番号・生年月日・性別がすべて登録されているかを判定します。
//
// 概要:
// info が nil（個人情報が未登録）の場合は、完了していません。
//
// 引数:
//   - account: ユーザー
//   - info: 個人情報
//
// 戻り値:
//   - ProfileCompletionStatus: 登録の完了状態
func EvaluateProfileCompletion(account ProfileAccount, info *PersonalInfo) ProfileCompletionStatus {
	if info == nil {
		return ProfileCompletionStatus{}
	}

	completed := account.AddressID != nil &&
		info.PhoneNumber != nil && !isBlank(*info.PhoneNumber) &&
		info.Birthday != nil &&
		info.Gender != ""

	return ProfileCompletionStatus{Completed: completed}
}
