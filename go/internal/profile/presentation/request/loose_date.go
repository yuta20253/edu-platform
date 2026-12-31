package request

import (
	"encoding/json"
	"time"
)

// dateLayout は、LooseDate が受け付ける日付の書式です。
const dateLayout = "2006-01-02"

// LooseDate は、日付として受ける項目です。値の有無を持ちます。
// YYYY-MM-DD の文字列だけを日付にし、それ以外（解釈できない文字列、存在しない日付、数値、
// 空文字、null、キー無し）は、エラーにせず未指定にします。
type LooseDate struct {
	value *time.Time
}

// Time は、日付（UTCの0時）を返します。
//
// 戻り値:
//   - *time.Time: 日付。未指定の場合は nil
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
