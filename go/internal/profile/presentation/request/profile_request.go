// Package request は、profile Context のリクエストボディの型を定義します。
package request

// UpdateProfileRequest は、PATCH /api/v1/profile のリクエストボディです。
// 各項目は、Railsの型変換（string・integer・date）に合わせて受けます。
// 型が合わない値でもバインドは失敗させず、必須・形式の検証は Model が行います。
type UpdateProfileRequest struct {
	Name        LooseString `json:"name"`
	NameKana    LooseString `json:"name_kana"`
	Gender      LooseString `json:"gender"`
	PhoneNumber LooseString `json:"phone_number"`
	AddressID   LooseInt    `json:"address_id"`
	Birthday    LooseDate   `json:"birthday"`
}
