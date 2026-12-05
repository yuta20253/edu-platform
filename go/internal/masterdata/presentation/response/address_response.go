package response

// AddressResponse は、住所のレスポンスです。street_address は含めません。
// Town・Prefecture は未設定のとき、キーを省略せず null を返します。
type AddressResponse struct {
	ID         uint                `json:"id"`
	PostalCode string              `json:"postal_code"`
	City       string              `json:"city"`
	Town       *string             `json:"town"`
	Prefecture *PrefectureResponse `json:"prefecture"`
}
