package request_test

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/request"
)

// 期待値は、同じ入力をRailsの ProfileUpdateForm（params.permit を経た値）に渡した結果です。

func TestLooseString_UnmarshalJSON(t *testing.T) {
	str := func(s string) *string { return &s }

	tests := []struct {
		name string
		json string
		want *string
	}{
		{name: "文字列はそのまま", json: `"山田"`, want: str("山田")},
		{name: "空文字は空文字のまま", json: `""`, want: str("")},
		{name: "空白だけの文字列もそのまま", json: `" "`, want: str(" ")},
		{name: "整数", json: `123`, want: str("123")},
		{name: "負の整数", json: `-5`, want: str("-5")},
		{name: "-0", json: `-0`, want: str("0")},
		{name: "int64に入らない整数", json: `12345678901234567890`, want: str("12345678901234567890")},
		{name: "小数", json: `1.5`, want: str("1.5")},
		{name: "整数値の小数", json: `100.0`, want: str("100.0")},
		{name: "指数表記", json: `1e3`, want: str("1000.0")},
		{name: "小さい指数表記", json: `1E-7`, want: str("1.0e-07")},
		{name: "固定表記で出せる最小", json: `0.0001`, want: str("0.0001")},
		{name: "指数表記になる小さい値", json: `0.00001`, want: str("1.0e-05")},
		{name: "固定表記で出せる最大", json: `999999999999999.0`, want: str("999999999999999.0")},
		{name: "指数表記になる大きい値", json: `1e15`, want: str("1.0e+15")},
		{name: "桁の多い小数", json: `123456789.123456789`, want: str("123456789.12345679")},
		{name: "巨大な指数", json: `1.5e300`, want: str("1.5e+300")},
		{name: "桁あふれ", json: `1e400`, want: str("Infinity")},
		{name: "null", json: `null`, want: nil},
		{name: "真偽値true", json: `true`, want: nil},
		{name: "真偽値false", json: `false`, want: nil},
		{name: "オブジェクト", json: `{"a":1}`, want: nil},
		{name: "配列", json: `[1]`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got request.LooseString
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("Unmarshal(%s) error = %v", tt.json, err)
			}

			if p := got.Ptr(); (p == nil) != (tt.want == nil) || (p != nil && *p != *tt.want) {
				t.Errorf("Ptr() = %v, want %v", p, tt.want)
			}
		})
	}

	t.Run("キー無しは未指定", func(t *testing.T) {
		var got struct {
			Name request.LooseString `json:"name"`
		}
		if err := json.Unmarshal([]byte(`{}`), &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if got.Name.Ptr() != nil {
			t.Errorf("Ptr() = %v, want nil", got.Name.Ptr())
		}
	})
}

func bigFromString(s string) *big.Int {
	n, _ := new(big.Int).SetString(s, 10)

	return n
}

type looseIntCase struct {
	name string
	json string
	want *big.Int
}

var looseIntCases = []looseIntCase{
	{name: "整数", json: `123`, want: big.NewInt(123)},
	{name: "負の整数", json: `-5`, want: big.NewInt(-5)},
	{name: "-0", json: `-0`, want: big.NewInt(0)},
	{name: "int64に入らない整数", json: `12345678901234567890`, want: bigFromString("12345678901234567890")},
	{name: "小数は切り捨て", json: `1.5`, want: big.NewInt(1)},
	{name: "負の小数は0へ切り捨て", json: `-1.9`, want: big.NewInt(-1)},
	{name: "整数値の小数", json: `100.0`, want: big.NewInt(100)},
	{name: "指数表記", json: `1e3`, want: big.NewInt(1000)},
	{name: "1未満の指数表記", json: `1E-7`, want: big.NewInt(0)},
	{name: "大きい指数表記", json: `1e20`, want: bigFromString("100000000000000000000")},
	{name: "桁あふれは未指定", json: `1e400`, want: nil},
	{name: "文字列の整数", json: `"12"`, want: big.NewInt(12)},
	{name: "先頭の整数部分", json: `"12abc"`, want: big.NewInt(12)},
	{name: "数字で始まらない文字列は0", json: `"abc"`, want: big.NewInt(0)},
	{name: "空文字は未指定", json: `""`, want: nil},
	{name: "空白だけは未指定", json: `" "`, want: nil},
	{name: "全角空白だけは未指定", json: `"　"`, want: nil},
	{name: "小数の文字列", json: `"1.5"`, want: big.NewInt(1)},
	{name: "指数表記の文字列", json: `"1e3"`, want: big.NewInt(1)},
	{name: "符号つき", json: `"-3"`, want: big.NewInt(-3)},
	{name: "プラス符号", json: `"+4"`, want: big.NewInt(4)},
	{name: "先頭の空白", json: `" 12"`, want: big.NewInt(12)},
	{name: "先頭の改行", json: `"\n12"`, want: big.NewInt(12)},
	{name: "先頭のノーブレークスペースは0", json: `"\u00a012"`, want: big.NewInt(0)},
	{name: "末尾の空白", json: `"12 "`, want: big.NewInt(12)},
	{name: "アンダースコア区切り", json: `"1_000"`, want: big.NewInt(1000)},
	{name: "連続するアンダースコアで打ち切り", json: `"1__0"`, want: big.NewInt(1)},
	{name: "末尾のアンダースコア", json: `"1_"`, want: big.NewInt(1)},
	{name: "先頭のアンダースコアは0", json: `"_1"`, want: big.NewInt(0)},
	{name: "符号の後の空白は0", json: `"- 3"`, want: big.NewInt(0)},
	{name: "0xの接頭辞は0", json: `"0x1A"`, want: big.NewInt(0)},
	{name: "0dの接頭辞", json: `"0d12"`, want: big.NewInt(12)},
	{name: "先頭の0", json: `"007"`, want: big.NewInt(7)},
	{name: "全角数字は0", json: `"１２"`, want: big.NewInt(0)},
	{name: "巨大な文字列", json: `"99999999999999999999"`, want: bigFromString("99999999999999999999")},
	{name: "null", json: `null`, want: nil},
	{name: "真偽値", json: `true`, want: nil},
	{name: "オブジェクト", json: `{"a":1}`, want: nil},
	{name: "配列", json: `[1]`, want: nil},
}

func TestLooseInt_UnmarshalJSON(t *testing.T) {
	for _, tt := range looseIntCases {
		t.Run(tt.name, func(t *testing.T) {
			var got request.LooseInt
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("Unmarshal(%s) error = %v", tt.json, err)
			}

			n := got.Int()
			if (n == nil) != (tt.want == nil) || (n != nil && n.Cmp(tt.want) != 0) {
				t.Errorf("Int() = %v, want %v", n, tt.want)
			}
		})
	}

	t.Run("キー無しは未指定", func(t *testing.T) {
		var got struct {
			ID request.LooseInt `json:"id"`
		}
		if err := json.Unmarshal([]byte(`{}`), &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if got.ID.Int() != nil {
			t.Errorf("Int() = %v, want nil", got.ID.Int())
		}
	})
}

func TestLooseDate_UnmarshalJSON(t *testing.T) {
	day := func(y int, m time.Month, d int) *time.Time {
		v := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

		return &v
	}

	tests := []struct {
		name string
		json string
		want *time.Time
	}{
		{name: "YYYY-MM-DD", json: `"2020-01-05"`, want: day(2020, 1, 5)},
		{name: "うるう日", json: `"2020-02-29"`, want: day(2020, 2, 29)},
		{name: "存在しない日付は未指定", json: `"2020-02-31"`, want: nil},
		{name: "うるう年でない2月29日は未指定", json: `"2021-02-29"`, want: nil},
		{name: "解釈できない文字列は未指定", json: `"abc"`, want: nil},
		{name: "ゼロ埋めのない書式は未指定", json: `"2020-1-5"`, want: nil},
		{name: "スラッシュ区切りは未指定", json: `"2020/01/05"`, want: nil},
		{name: "空文字は未指定", json: `""`, want: nil},
		{name: "数値は未指定", json: `20200105`, want: nil},
		{name: "nullは未指定", json: `null`, want: nil},
		{name: "真偽値は未指定", json: `true`, want: nil},
		{name: "配列は未指定", json: `["2020-01-05"]`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got request.LooseDate
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("Unmarshal(%s) error = %v（エラーにしない）", tt.json, err)
			}

			if p := got.Time(); (p == nil) != (tt.want == nil) || (p != nil && !p.Equal(*tt.want)) {
				t.Errorf("Time() = %v, want %v", p, tt.want)
			}
		})
	}

	t.Run("キー無しは未指定", func(t *testing.T) {
		var got struct {
			Birthday request.LooseDate `json:"birthday"`
		}
		if err := json.Unmarshal([]byte(`{}`), &got); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if got.Birthday.Time() != nil {
			t.Errorf("Time() = %v, want nil", got.Birthday.Time())
		}
	})
}

func bind(t *testing.T, body string) (request.UpdateProfileRequest, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	var req request.UpdateProfileRequest
	err := c.ShouldBindJSON(&req)

	return req, err
}

func TestUpdateProfileRequest_Bind(t *testing.T) {
	t.Run("全項目", func(t *testing.T) {
		req, err := bind(t, `{"name":"山田","name_kana":"ヤマダ","gender":"male",`+
			`"phone_number":"09012345678","address_id":3,"birthday":"2000-01-02"}`)
		if err != nil {
			t.Fatalf("ShouldBindJSON() error = %v", err)
		}

		if *req.Name.Ptr() != "山田" || *req.NameKana.Ptr() != "ヤマダ" || *req.Gender.Ptr() != "male" ||
			*req.PhoneNumber.Ptr() != "09012345678" || req.AddressID.Int().Int64() != 3 ||
			req.Birthday.Time().Format(time.DateOnly) != "2000-01-02" {
			t.Errorf("バインド結果 = %+v", req)
		}
	})

	t.Run("型が合わない値でもバインドは失敗しない", func(t *testing.T) {
		req, err := bind(t, `{"name":123,"address_id":"abc","birthday":20200105,"gender":true}`)
		if err != nil {
			t.Fatalf("ShouldBindJSON() error = %v", err)
		}

		if *req.Name.Ptr() != "123" || req.AddressID.Int().Sign() != 0 ||
			req.Birthday.Time() != nil || req.Gender.Ptr() != nil {
			t.Errorf("バインド結果 = %+v", req)
		}
	})

	t.Run("キーが無い項目は未指定で、必須の検証はバインドで行わない", func(t *testing.T) {
		req, err := bind(t, `{}`)
		if err != nil {
			t.Fatalf("ShouldBindJSON() error = %v", err)
		}

		if req.Name.Ptr() != nil || req.PhoneNumber.Ptr() != nil ||
			req.AddressID.Int() != nil || req.Birthday.Time() != nil {
			t.Errorf("バインド結果 = %+v", req)
		}
	})

	t.Run("JSONとして不正な本文はエラー", func(t *testing.T) {
		if _, err := bind(t, `{"name":`); err == nil {
			t.Error("ShouldBindJSON() error = nil, want エラー")
		}
	})
}
