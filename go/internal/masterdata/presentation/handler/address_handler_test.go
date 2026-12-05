package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

const prefectureRequiredBody = `{"errors":["都道府県は必須です。"]}`

// addressEnv は、住所検索のテストで使うルーターと、作成したデータの識別子です。
type addressEnv struct {
	router                 *gin.Engine
	errorCount             *int
	pref, withTown, noTown uint
	prefName, city         string
}

func setupAddressEnv(t *testing.T) addressEnv {
	t.Helper()

	tx := mustBegin(t, testdb.Addresses)
	u := testdb.Unique(t)
	e := addressEnv{prefName: "県" + u, city: "市" + u, errorCount: new(int)}
	e.pref = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": e.prefName})
	otherPref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "別県" + u})
	e.withTown = testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": e.pref, "postal_code": "060-0001", "city": e.city, "town": "町域",
		"street_address": "1-2-3",
	})
	e.noTown = testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": e.pref, "postal_code": "060-0002", "city": e.city + "B", "town": nil,
	})
	testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": otherPref, "postal_code": "060-0003", "city": e.city,
	})

	e.router = newTestRouter(t, e.errorCount)
	e.router.GET("/addresses", NewAddressHandler(application.NewService(tx)).Index)

	return e
}

// target は、prefecture_id と追加のクエリを持つ検索のパスを返します。
func addressTarget(prefectureID string, extra url.Values) string {
	values := url.Values{"prefecture_id": {prefectureID}}
	for k, v := range extra {
		values[k] = v
	}

	return "/addresses?" + values.Encode()
}

func TestAddressHandler_Index_PrefectureRequired(t *testing.T) {
	e := setupAddressEnv(t)

	tests := []struct{ name, target string }{
		{name: "未指定", target: "/addresses"},
		{name: "空文字", target: addressTarget("", nil)},
		{name: "半角スペースのみ", target: addressTarget("  ", nil)},
		{name: "全角スペースを含む空白のみ", target: addressTarget(" 　\t", nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := get(e.router, tt.target)

			if w.Code != http.StatusBadRequest || w.Body.String() != prefectureRequiredBody {
				t.Errorf("status = %d, body = %q, want %d, %q",
					w.Code, w.Body.String(), http.StatusBadRequest, prefectureRequiredBody)
			}
			// c.Error は1回だけ呼ぶ
			if *e.errorCount != 1 {
				t.Errorf("c.Errorの件数 = %d, want 1", *e.errorCount)
			}
		})
	}
}

func TestAddressHandler_Index_PrefectureID(t *testing.T) {
	e := setupAddressEnv(t)
	prefID := strconv.FormatUint(uint64(e.pref), 10)

	t.Run("整数として解釈できないとき、422にせず200と[]が返る", func(t *testing.T) {
		w := get(e.router, addressTarget("abc", nil))

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})

	t.Run("<id>abcのとき、その都道府県の住所が返る", func(t *testing.T) {
		w := get(e.router, addressTarget(prefID+"abc", nil))

		got := mustDecode[[]map[string]any](t, w)
		if w.Code != http.StatusOK || len(got) != 2 {
			t.Errorf("status = %d, body = %q, want 200 と2件", w.Code, w.Body.String())
		}
	})

	t.Run("正常系ではc.Errorを呼ばない", func(t *testing.T) {
		get(e.router, addressTarget(prefID, nil))

		if *e.errorCount != 0 {
			t.Errorf("c.Errorの件数 = %d, want 0", *e.errorCount)
		}
	})
}

func TestAddressHandler_Index_Response(t *testing.T) {
	e := setupAddressEnv(t)
	prefID := strconv.FormatUint(uint64(e.pref), 10)

	t.Run("city・townが空文字でも200が返り、絞り込まれない", func(t *testing.T) {
		w := get(e.router, addressTarget(prefID, url.Values{"city": {""}, "town": {""}}))

		got := mustDecode[[]map[string]any](t, w)
		if w.Code != http.StatusOK || len(got) != 2 {
			t.Errorf("status = %d, len = %d, want 200 と2件 (body=%q)", w.Code, len(got), w.Body.String())
		}
	})

	t.Run("townが未設定の住所でtownがnullになる", func(t *testing.T) {
		w := get(e.router, addressTarget(prefID, url.Values{"city": {e.city + "B"}}))

		got := mustDecode[[]map[string]any](t, w)
		if len(got) != 1 {
			t.Fatalf("len = %d, want 1 (%v)", len(got), got)
		}
		if town, ok := got[0]["town"]; !ok || town != nil {
			t.Errorf("town = %v (存在=%v), want null", town, ok)
		}
	})

	t.Run("id・postal_code・city・town・prefectureのみで返り、street_addressを含めない", func(t *testing.T) {
		w := get(e.router, addressTarget(prefID, url.Values{"town": {"町域"}}))

		want := map[string]any{
			"id": float64(e.withTown), "postal_code": "060-0001", "city": e.city, "town": "町域",
			"prefecture": map[string]any{"id": float64(e.pref), "name": e.prefName},
		}
		// street_address を持つ住所を検索しているため、含まれていれば want と一致しない
		got := mustDecode[[]map[string]any](t, w)
		if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("response = %v, want [%v]", got, want)
		}
	})

	t.Run("0件のとき[]で返る", func(t *testing.T) {
		w := get(e.router, addressTarget(prefID, url.Values{"city": {"存在しない市" + e.city}}))

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})
}

func TestAddressHandler_Index_DBError(t *testing.T) {
	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/addresses", NewAddressHandler(mustClosedService(t)).Index)

	w := get(router, "/addresses?prefecture_id=1")

	if w.Code != http.StatusInternalServerError || w.Body.String() != internalErrorBody {
		t.Errorf("status = %d, body = %q, want %d, %q",
			w.Code, w.Body.String(), http.StatusInternalServerError, internalErrorBody)
	}
	if errorCount != 1 {
		t.Errorf("c.Errorの件数 = %d, want 1", errorCount)
	}
}

func TestToAddressResponses(t *testing.T) {
	town := "町域"

	tests := []struct {
		name  string
		items []application.AddressItem
		want  string
	}{
		{name: "nilの入力で[]になる", items: nil, want: `[]`},
		{
			name: "都道府県が未設定の行でprefectureがnullになる（キーは存在する）",
			items: []application.AddressItem{
				{ID: 1, PostalCode: "060-0001", City: "札幌市"},
			},
			want: `[{"id":1,"postal_code":"060-0001","city":"札幌市","town":null,"prefecture":null}]`,
		},
		{
			name: "都道府県とtownがあれば値になる",
			items: []application.AddressItem{{
				ID: 2, PostalCode: "060-0002", City: "札幌市", Town: &town,
				Prefecture: &application.PrefectureItem{ID: 3, Name: "北海道"},
			}},
			want: `[{"id":2,"postal_code":"060-0002","city":"札幌市","town":"町域",` +
				`"prefecture":{"id":3,"name":"北海道"}}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(toAddressResponses(tt.items))
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(b) != tt.want {
				t.Errorf("toAddressResponses() = %s, want %s", b, tt.want)
			}
		})
	}
}

func TestToValidationError(t *testing.T) {
	err := toValidationError(errors.New("バインドに失敗しました"))

	if err.StatusCode() != http.StatusUnprocessableEntity {
		t.Errorf("StatusCode() = %d, want %d", err.StatusCode(), http.StatusUnprocessableEntity)
	}
	if fields := err.Fields(); len(fields) != 1 || fields[0].Message != "バインドに失敗しました" {
		t.Errorf("Fields() = %+v, want 失敗の内容を持つ1件", fields)
	}
}

func TestAddressHandler_Index_BindFailure(t *testing.T) {
	failBinding(t)

	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/addresses", NewAddressHandler(mustClosedService(t)).Index)

	assertBindFailure(t, get(router, "/addresses?prefecture_id=1"), errorCount)
}
