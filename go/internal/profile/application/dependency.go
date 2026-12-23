package application

import "context"

// dependency.go は、profile Context が他Contextから受け取る参照手段のインターフェースと、
// 他Contextへ渡す型を宣言します。ルート直下に置くと、ルートと presentation・infrastructure が
// 互いを import する循環になるため、application/ に置きます。

// AddressDirectory は master-data が管理する住所を参照します。
type AddressDirectory interface {
	// ExistsAddress は、指定した住所が実在するかを返します。
	ExistsAddress(ctx context.Context, id uint) (bool, error)
	// FindAddressByID は、指定した住所を返します。存在しない場合は found が false です。
	FindAddressByID(ctx context.Context, id uint) (view AddressView, found bool, err error)
}

// AddressView は住所の参照結果です。
type AddressView struct {
	ID             uint
	PostalCode     string
	City           string
	Town           *string
	PrefectureID   *uint   // 都道府県が未設定の住所ではnil
	PrefectureName *string // 同上
}
