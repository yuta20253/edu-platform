package request

import (
	"encoding/json"
	"strconv"
	"strings"
)

// LooseString は、文字列として受ける項目です。数値は10進表記、真偽値は "t"・"f" にします。
// null・オブジェクト・配列は未指定です。
type LooseString struct{ value *string }

// LooseUint は、識別子として受ける項目です。文字列は ParseID と同じ読み方をし、
// 識別子にできない値は0にします。null・空白だけの文字列・オブジェクト・配列は未指定です。
type LooseUint struct{ value *uint }

// LooseUintList は、識別子の配列として受ける項目です。配列でない値と、要素にオブジェクトか
// 配列を含む値は「渡されていない」とします。空の要素（null・false・空白だけの文字列）は除きます。
type LooseUintList struct {
	ids      []uint
	provided bool
	invalid  bool
}

// Ptr は、値を返します。
//
// 戻り値:
//   - *string: 値。未指定の場合は nil
func (s LooseString) Ptr() *string { return s.value }

// UnmarshalJSON は、JSONの値を文字列へ変換します。
func (s *LooseString) UnmarshalJSON(data []byte) error {
	s.value = nil
	var v string
	switch c := data[0]; {
	case c == '"':
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
	case c == 't' || c == 'f':
		v = string(c)
	case c == '-' || (c >= '0' && c <= '9'):
		v = numberToString(string(data))
	default:
		return nil
	}
	s.value = &v
	return nil
}

// Ptr は、値を返します。
//
// 戻り値:
//   - *uint: 値。未指定の場合は nil
func (u LooseUint) Ptr() *uint { return u.value }

// UnmarshalJSON は、JSONの値を識別子へ変換します。
func (u *LooseUint) UnmarshalJSON(data []byte) error {
	var s LooseString
	if err := s.UnmarshalJSON(data); err != nil {
		return err
	}

	u.value = nil
	if s.value == nil || strings.TrimSpace(*s.value) == "" {
		return nil
	}
	id := ParseID(*s.value)
	if string(data) == "true" {
		id = 1
	}
	u.value = &id

	return nil
}

// IDs は、識別子を指定の順に返します。
//
// 概要:
// 重複は除きません。
//
// 戻り値:
//   - []uint: 識別子の一覧
func (l LooseUintList) IDs() []uint { return l.ids }

// Provided は、配列が渡されたかを返します。
//
// 戻り値:
//   - bool: 渡されたなら真
func (l LooseUintList) Provided() bool { return l.provided }

// Invalid は、識別子にできない要素があるかを返します。
//
// 戻り値:
//   - bool: あるなら真
func (l LooseUintList) Invalid() bool { return l.invalid }

// UnmarshalJSON は、JSONの配列を識別子の配列へ変換します。
func (l *LooseUintList) UnmarshalJSON(data []byte) error {
	*l = LooseUintList{}

	var items []json.RawMessage
	// 配列でない値は読み取れず、「渡されていない」になる
	if err := json.Unmarshal(data, &items); err != nil || items == nil {
		return nil //nolint:nilerr // 型の違いはエラーにしない
	}

	list := LooseUintList{provided: true}
	for _, item := range items {
		if item[0] == '{' || item[0] == '[' {
			return nil
		}
		list.add(item)
	}
	*l = list
	return nil
}

// numberToString は、JSONの数値を10進表記の文字列にします。
//
// 概要:
// 小数は 1.5・100.0・1.0e+15 の形です。
//
// 引数:
//   - lit: JSONの数値の表記
//
// 戻り値:
//   - string: 文字列
func numberToString(lit string) string {
	if lit == "-0" {
		return "0"
	}
	if !strings.ContainsAny(lit, ".eE") {
		return lit
	}

	// 表せない大きさの値は、ParseFloat が無限大を返す
	f, _ := strconv.ParseFloat(lit, 64)
	format := byte('f')
	if abs := max(f, -f); abs != 0 && (abs < 1e-4 || abs >= 1e15) {
		format = 'e'
	}
	text := strconv.FormatFloat(f, format, -1, 64)
	if strings.HasSuffix(text, "Inf") {
		return strings.TrimPrefix(text, "+") + "inity"
	}

	mantissa, exponent, hasExponent := strings.Cut(text, "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	if hasExponent {
		mantissa += "e" + exponent
	}

	return mantissa
}

// add は、配列の1要素を加えます。
//
// 引数:
//   - item: 配列の要素
func (l *LooseUintList) add(item json.RawMessage) {
	var s LooseString
	// item は読み取り済みの JSON の一部のため、失敗しない
	_ = s.UnmarshalJSON(item)
	if s.value == nil || string(item) == "false" || strings.TrimSpace(*s.value) == "" {
		return
	}
	text := strings.TrimSpace(*s.value)
	// 小数の数値は整数部分を使う
	if item[0] != '"' {
		text, _, _ = strings.Cut(text, ".")
	}
	if id, err := strconv.ParseUint(text, 10, strconv.IntSize); err == nil {
		l.ids = append(l.ids, uint(id))
	} else {
		l.invalid = true
	}
}
