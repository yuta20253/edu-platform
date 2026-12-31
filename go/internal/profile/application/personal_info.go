package application

import (
	"regexp"
	"time"
)

// phoneNumberPattern は、ASCIIの数字10〜11桁です。Goの \d はASCIIのみで、$ は末尾の改行を許しません。
var phoneNumberPattern = regexp.MustCompile(`^[0-9]{10,11}$`)

// PersonalInfo は、user_personal_infos テーブルのモデルです。
// deleted_at の列は持ちません。このContextは論理削除を行わず、論理削除済みの行も区別せずに扱います。
type PersonalInfo struct {
	ID          uint       `gorm:"column:id;primaryKey"`
	UserID      uint       `gorm:"column:user_id"`
	PhoneNumber *string    `gorm:"column:phone_number"`
	Birthday    *time.Time `gorm:"column:birthday"`
	Gender      Gender     `gorm:"column:gender"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName は、対応するテーブル名を返します。
func (PersonalInfo) TableName() string { return "user_personal_infos" }

// ValidatePhoneNumber は、電話番号を検証します。
//
// 概要:
// nil・空白だけ（空文字を含む）、またはASCIIの数字10〜11桁なら通します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidPhoneNumber: 形式が正しくない
func (i PersonalInfo) ValidatePhoneNumber() error {
	if i.PhoneNumber == nil || isBlank(*i.PhoneNumber) {
		return nil
	}

	if !phoneNumberPattern.MatchString(*i.PhoneNumber) {
		return ErrInvalidPhoneNumber
	}

	return nil
}

// ValidateGender は、性別が male・female・other のいずれかであることを検証します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidGender: いずれでもない
func (i PersonalInfo) ValidateGender() error {
	if _, err := i.Gender.Value(); err != nil {
		return ErrInvalidGender
	}

	return nil
}

// ValidateBirthday は、生年月日が today より後でないことを検証します。
//
// 引数:
//   - today: 日本時間の今日の日付
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrBirthdayInFuture: today より後
func (i PersonalInfo) ValidateBirthday(today time.Time) error {
	if i.Birthday != nil && dayKey(*i.Birthday) > dayKey(today) {
		return ErrBirthdayInFuture
	}

	return nil
}

// dayKey は、t の年月日を比較できる整数にします。
//
// 概要:
// t のタイムゾーンでの暦日です。
//
// 引数:
//   - t: 日時
//
// 戻り値:
//   - int: 年月日を表す整数
func dayKey(t time.Time) int {
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}
