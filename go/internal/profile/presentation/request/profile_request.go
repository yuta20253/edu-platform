// Package request は、profile Context のリクエストボディの型を定義します。
package request

import (
	"encoding/json"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// dateLayout は、LooseDate が受け付ける日付の書式です。
const dateLayout = "2006-01-02"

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

// LooseString は、文字列として受ける項目です。値の有無を持ちます。
// 文字列はそのまま、数値は10進表記の文字列にします。
// null・真偽値・オブジェクト・配列・キー無しは、未指定です。
type LooseString struct {
	value *string
}

// Ptr は、値を返します。未指定の場合は nil です。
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

// LooseInt は、整数として受ける項目です。値の有無を持ちます。
// 整数はそのまま、小数は小数点以下を切り捨て、文字列は先頭の整数部分（Rubyの to_i）にします。
// 空文字・空白だけの文字列・null・真偽値・オブジェクト・配列・キー無しは、未指定です。
// int64に入らない値も保持します。
type LooseInt struct {
	value *big.Int
}

// Int は、値を返します。未指定の場合は nil です。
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
			i.value = rubyToI(v)
		}
	case kindNumber:
		i.value = numberToInt(string(data))
	}

	return nil
}

// LooseDate は、日付として受ける項目です。値の有無を持ちます。
// YYYY-MM-DD の文字列だけを日付にし、それ以外（解釈できない文字列、存在しない日付、数値、
// 空文字、null、キー無し）は、エラーにせず未指定にします。
type LooseDate struct {
	value *time.Time
}

// Time は、日付（UTCの0時）を返します。未指定の場合は nil です。
func (d LooseDate) Time() *time.Time {
	if d.value == nil {
		return nil
	}

	v := *d.value

	return &v
}

// UnmarshalJSON は、JSONの値を日付へ変換します。変換できない値でもエラーにしません。
func (d *LooseDate) UnmarshalJSON(data []byte) error {
	d.value = nil

	if jsonKind(data) != kindString {
		return nil
	}

	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	if parsed, err := time.Parse(dateLayout, v); err == nil {
		d.value = &parsed
	}

	return nil
}

type kind int

const (
	kindOther kind = iota
	kindString
	kindNumber
)

// jsonKind は、JSONの値が文字列・数値・それ以外のどれかを返します。
func jsonKind(data []byte) kind {
	if len(data) == 0 {
		return kindOther
	}

	switch c := data[0]; {
	case c == '"':
		return kindString
	case c == '-' || (c >= '0' && c <= '9'):
		return kindNumber
	}

	return kindOther
}

// isIntegerLiteral は、JSONの数値の字面が、小数点も指数も持たない整数かを返します。
func isIntegerLiteral(lit string) bool {
	return !strings.ContainsAny(lit, ".eE")
}

// numberToString は、JSONの数値を、Rubyの to_s と同じ10進表記の文字列にします。
func numberToString(lit string) string {
	if isIntegerLiteral(lit) {
		n, _ := new(big.Int).SetString(lit, 10)

		return n.String()
	}

	f, _ := strconv.ParseFloat(lit, 64)

	return rubyFloatToS(f)
}

// numberToInt は、JSONの数値を、小数点以下を切り捨てた整数にします。有限でない値は nil です。
func numberToInt(lit string) *big.Int {
	if isIntegerLiteral(lit) {
		n, _ := new(big.Int).SetString(lit, 10)

		return n
	}

	f, _ := strconv.ParseFloat(lit, 64)
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return nil
	}

	n, _ := new(big.Float).SetFloat64(f).Int(nil)

	return n
}

// isBlank は、s が空、または空白だけかを返します。
func isBlank(s string) bool {
	return strings.TrimFunc(s, unicode.IsSpace) == ""
}
