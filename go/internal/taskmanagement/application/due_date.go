package application

import (
	"database/sql/driver"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// dueDatePattern は、期限日として受け付ける形です。年4桁・月・日を同じ区切りで並べた形か8桁の数字で、
// 後ろに時刻（使いません）が続いてもよいものです。
var dueDatePattern = regexp.MustCompile(
	`^(?:(\d{4})-(\d{1,2})-(\d{1,2})|(\d{4})/(\d{1,2})/(\d{1,2})|` +
		`(\d{4})\.(\d{1,2})\.(\d{1,2})|(\d{4})(\d{2})(\d{2}))` +
		`(?:(?:T|\s+)\d{1,2}:\d{2}(?::\d{2}(?:\.\d+)?)?(?:Z|[+-]\d{2}:\d{2})?)?$`,
)

// DueDate は、タスクの期限日です。ゼロ値は未設定です。
type DueDate struct {
	// value は日付の UTC の0時です。
	value *time.Time
}

// NewDueDate は、入力の文字列から DueDate を作ります。前後の空白は除きます。
// 空白だけの入力は未設定です。受け付けない形、実在しない日付、年0は ErrInvalidDueDate です。
func NewDueDate(raw string) (DueDate, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return DueDate{}, nil
	}

	m := dueDatePattern.FindStringSubmatch(s)
	if m == nil {
		return DueDate{}, ErrInvalidDueDate
	}

	// 一致した形の3つの組（年・月・日）だけが空でないため、連結すると年・月・日の順になる
	var parts []int
	for _, group := range m[1:] {
		if group == "" {
			continue
		}
		n, err := strconv.Atoi(group)
		if err != nil {
			return DueDate{}, ErrInvalidDueDate
		}
		parts = append(parts, n)
	}

	year, month, day := parts[0], time.Month(parts[1]), parts[2]
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	// 年0は date 型の列に書き込めない
	if year < 1 || date.Year() != year || date.Month() != month || date.Day() != day {
		return DueDate{}, ErrInvalidDueDate
	}

	return DueDate{value: &date}, nil
}

// IsZero は、未設定かを返します。
//
// 戻り値:
//   - bool: 未設定なら真
func (d DueDate) IsZero() bool { return d.value == nil }

// String は YYYY/MM/DD 形式の文字列を返します。未設定は空文字列です。
func (d DueDate) String() string {
	if d.value == nil {
		return ""
	}

	return d.value.Format("2006/01/02")
}

// Ptr は、日付（UTC の0時）を返します。
//
// 戻り値:
//   - *time.Time: 日付。未設定は nil
func (d DueDate) Ptr() *time.Time {
	if d.value == nil {
		return nil
	}

	v := *d.value

	return &v
}

// Before は、other より前の日かを返します。
//
// 引数:
//   - other: 比べる日付
//
// 戻り値:
//   - bool: 前なら真。どちらかが未設定の場合は偽
func (d DueDate) Before(other DueDate) bool {
	return d.value != nil && other.value != nil && d.value.Before(*other.value)
}

// After は、other より後の日かを返します。
//
// 引数:
//   - other: 比べる日付
//
// 戻り値:
//   - bool: 後なら真。どちらかが未設定の場合は偽
func (d DueDate) After(other DueDate) bool {
	return d.value != nil && other.value != nil && d.value.After(*other.value)
}

// Scan は、date 型の列の値（NULL を含む）を読み込みます。
//
// 引数:
//   - src: 列の値
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 型が正しくないエラー: src が time.Time でも nil でもない
func (d *DueDate) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		d.value = nil
	case time.Time:
		date := time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
		d.value = &date
	default:
		return fmt.Errorf("期限日の列の型が正しくありません: %T", src)
	}

	return nil
}

// Value は、列に書き込む日付の文字列を返します。
//
// 戻り値:
//   - driver.Value: 日付の文字列。未設定は NULL
//   - error: 失敗の内容
func (d DueDate) Value() (driver.Value, error) {
	if d.value == nil {
		return nil, nil
	}

	// time.Time で渡すと、0001-01-01 はゼロ値のため、ドライバが 0000-00-00 として送る
	return d.value.Format(time.DateOnly), nil
}
