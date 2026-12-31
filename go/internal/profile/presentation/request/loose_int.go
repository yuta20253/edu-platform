package request

import (
	"encoding/json"
	"math/big"
)

// LooseInt は、整数として受ける項目です。値の有無を持ちます。
// 整数はそのまま、小数は小数点以下を切り捨て、文字列は先頭の整数部分（先頭の整数部分を読み取る）にします。
// 空文字・空白だけの文字列・null・真偽値・オブジェクト・配列・キー無しは、未指定です。
// int64に入らない値も保持します。
type LooseInt struct {
	value *big.Int
}

// Int は、値を返します。
//
// 戻り値:
//   - *big.Int: 値。未指定の場合は nil
func (i LooseInt) Int() *big.Int {
	if i.value == nil {
		return nil
	}

	return new(big.Int).Set(i.value)
}

// UnmarshalJSON は、JSONの値を整数へ変換します。変換できない値でもエラーにしません。
func (i *LooseInt) UnmarshalJSON(data []byte) error {
	i.value = nil

	switch jsonKind(data) {
	case kindString:
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		if !isBlank(v) {
			i.value = parseIntPrefix(v)
		}
	case kindNumber:
		i.value = numberToInt(string(data))
	}

	return nil
}
