package request

import (
	"encoding/json"
)

// LooseString は、文字列として受ける項目です。値の有無を持ちます。
// 文字列はそのまま、数値は10進表記の文字列にします。
// null・真偽値・オブジェクト・配列・キー無しは、未指定です。
type LooseString struct {
	value *string
}

// Ptr は、値を返します。
//
// 戻り値:
//   - *string: 値。未指定の場合は nil
func (s LooseString) Ptr() *string { return s.value }

// UnmarshalJSON は、JSONの値を文字列へ変換します。変換できない値でもエラーにしません。
func (s *LooseString) UnmarshalJSON(data []byte) error {
	s.value = nil

	switch jsonKind(data) {
	case kindString:
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		s.value = &v
	case kindNumber:
		v := numberToString(string(data))
		s.value = &v
	}

	return nil
}
