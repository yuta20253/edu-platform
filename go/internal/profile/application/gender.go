package application

import (
	"database/sql/driver"
	"fmt"
	"strconv"
)

// Gender は性別です。DBの列は整数（male=0・female=1・other=2）で、この型が相互に変換します。
type Gender string

// 性別の値です。
const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
	GenderOther  Gender = "other"
)

// Value は、DBへ書き込む整数を返します。
//
// 戻り値:
//   - driver.Value: 整数
//   - error: 失敗の内容
//
// エラー:
//   - 書き込めないエラー: 3値以外
func (g Gender) Value() (driver.Value, error) {
	switch g {
	case GenderMale:
		return int64(0), nil
	case GenderFemale:
		return int64(1), nil
	case GenderOther:
		return int64(2), nil
	}

	return nil, fmt.Errorf("性別%qはDBに書き込めません", string(g))
}

// Scan は、DBから読んだ整数を性別へ変換します。
//
// 概要:
// NULLは空文字になります。
//
// 引数:
//   - src: 列の値
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 読めないエラー: 値の型が扱えないか、整数として読めないか、範囲外
func (g *Gender) Scan(src any) error {
	var n int64

	switch v := src.(type) {
	case nil:
		*g = ""

		return nil
	case int64:
		n = v
	case []byte:
		parsed, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("性別の値%qを整数として読めません: %w", v, err)
		}
		n = parsed
	default:
		return fmt.Errorf("性別の値の型%Tを読めません", src)
	}

	switch n {
	case 0:
		*g = GenderMale
	case 1:
		*g = GenderFemale
	case 2:
		*g = GenderOther
	default:
		return fmt.Errorf("性別の値%dは範囲外です", n)
	}

	return nil
}
