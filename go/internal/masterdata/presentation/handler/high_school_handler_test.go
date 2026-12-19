package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// setupHighSchoolHandler は、都道府県と、school_code を持つ高校を1件作ります。
func setupHighSchoolHandler(t *testing.T) (tx *gorm.DB, pref, school uint, suffix string) {
	t.Helper()

	tx = mustBegin(t, testdb.HighSchools)
	suffix = testdb.Unique(t)
	pref = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + suffix})
	school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": pref, "name": "高校A" + suffix, "school_code": "S" + suffix, "csv_managed": true,
	})

	return tx, pref, school, suffix
}

func TestHighSchoolHandler_Index(t *testing.T) {
	tx, pref, school, _ := setupHighSchoolHandler(t)

	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/high_schools", NewHighSchoolHandler(application.NewService(tx)).Index)

	prefID := strconv.FormatUint(uint64(pref), 10)
	query := func(values url.Values) string { return "/high_schools?" + values.Encode() }

	t.Run("prefecture_idが未指定・空文字・空白のみのとき、400にせず200と[]が返る", func(t *testing.T) {
		tests := []struct{ name, target string }{
			{name: "未指定", target: "/high_schools"},
			{name: "空文字", target: query(url.Values{"prefecture_id": {""}})},
			{name: "空白のみ", target: query(url.Values{"prefecture_id": {" 　"}})},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				w := get(router, tt.target)

				if w.Code != http.StatusOK || w.Body.String() != "[]" {
					t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
				}
			})
		}
	})

	t.Run("prefecture_idが整数として解釈できないとき、422にせず200と[]が返る", func(t *testing.T) {
		w := get(router, query(url.Values{"prefecture_id": {"abc"}}))

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})

	t.Run("prefecture_idが<id>abcのとき、その都道府県の高校が返る", func(t *testing.T) {
		w := get(router, query(url.Values{"prefecture_id": {prefID + "abc"}}))

		got := mustDecode[[]map[string]any](t, w)
		if w.Code != http.StatusOK || len(got) != 1 || got[0]["id"] != float64(school) {
			t.Errorf("status = %d, body = %q, want 200 と id=%d の1件", w.Code, w.Body.String(), school)
		}
	})
}

func TestHighSchoolHandler_Index_Response(t *testing.T) {
	tx, pref, school, u := setupHighSchoolHandler(t)
	router := newTestRouter(t, new(int))
	router.GET("/high_schools", NewHighSchoolHandler(application.NewService(tx)).Index)

	prefID := strconv.FormatUint(uint64(pref), 10)
	query := func(values url.Values) string { return "/high_schools?" + values.Encode() }

	t.Run("keywordが空文字でも200が返る", func(t *testing.T) {
		w := get(router, query(url.Values{"prefecture_id": {prefID}, "keyword": {""}}))

		if got := mustDecode[[]map[string]any](t, w); w.Code != http.StatusOK || len(got) != 1 {
			t.Errorf("status = %d, body = %q, want 200 と1件", w.Code, w.Body.String())
		}
	})

	t.Run("id・name・csv_managedのみを含み、school_code・prefecture_idを含めない", func(t *testing.T) {
		w := get(router, query(url.Values{"prefecture_id": {prefID}, "keyword": {"高校A"}}))

		want := map[string]any{"id": float64(school), "name": "高校A" + u, "csv_managed": true}
		got := mustDecode[[]map[string]any](t, w)
		if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("response = %v, want [%v]", got, want)
		}
	})

	t.Run("0件のとき[]で返る", func(t *testing.T) {
		w := get(router, query(url.Values{"prefecture_id": {prefID}, "keyword": {"存在しない" + u}}))

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})
}

func TestHighSchoolHandler_Index_DBError(t *testing.T) {
	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/high_schools", NewHighSchoolHandler(mustClosedService(t)).Index)

	w := get(router, "/high_schools?prefecture_id=1")

	if w.Code != http.StatusInternalServerError || w.Body.String() != internalErrorBody {
		t.Errorf("status = %d, body = %q, want %d, %q",
			w.Code, w.Body.String(), http.StatusInternalServerError, internalErrorBody)
	}
	if errorCount != 1 {
		t.Errorf("c.Errorの件数 = %d, want 1", errorCount)
	}
}

func TestHighSchoolHandler_ListGrades(t *testing.T) {
	tx := mustBegin(t, testdb.Grades)
	u := testdb.Unique(t)
	pref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	school := testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": pref, "name": "高校" + u,
	})
	grade := testdb.Insert(t, tx, testdb.Grades, map[string]any{"high_school_id": school, "year": 2})

	var errorCount int
	router := newTestRouter(t, &errorCount)
	// パスパラメータを :id から読むことを確かめるため、ルートも :id で登録する
	router.GET("/high_schools/:id/grades", NewHighSchoolHandler(application.NewService(tx)).ListGrades)

	schoolID := strconv.FormatUint(uint64(school), 10)

	t.Run("id・year・display_nameのみを含み、high_school_idを含めない", func(t *testing.T) {
		w := get(router, "/high_schools/"+schoolID+"/grades")

		want := map[string]any{"id": float64(grade), "year": float64(2), "display_name": "高２生"}
		got := mustDecode[[]map[string]any](t, w)
		if w.Code != http.StatusOK || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("status = %d, response = %v, want 200, [%v]", w.Code, got, want)
		}
	})

	t.Run("存在しない高校の識別子で200と[]が返る（404にしない）", func(t *testing.T) {
		w := get(router, "/high_schools/"+strconv.FormatUint(uint64(school)+1_000_000, 10)+"/grades")

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})

	t.Run("idがabcのとき、422にせず200と[]が返る", func(t *testing.T) {
		w := get(router, "/high_schools/abc/grades")

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})

	t.Run("idが<id>abcのとき、その高校の学年が返る", func(t *testing.T) {
		w := get(router, "/high_schools/"+schoolID+"abc/grades")

		got := mustDecode[[]map[string]any](t, w)
		if w.Code != http.StatusOK || len(got) != 1 || got[0]["id"] != float64(grade) {
			t.Errorf("status = %d, body = %q, want 200 と id=%d の1件", w.Code, w.Body.String(), grade)
		}
	})
}

func TestHighSchoolHandler_ListGrades_DBError(t *testing.T) {
	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/high_schools/:id/grades", NewHighSchoolHandler(mustClosedService(t)).ListGrades)

	w := get(router, "/high_schools/1/grades")

	if w.Code != http.StatusInternalServerError || w.Body.String() != internalErrorBody {
		t.Errorf("status = %d, body = %q, want %d, %q",
			w.Code, w.Body.String(), http.StatusInternalServerError, internalErrorBody)
	}
	if errorCount != 1 {
		t.Errorf("c.Errorの件数 = %d, want 1", errorCount)
	}
}

func TestToHighSchoolResponses(t *testing.T) {
	tests := []struct {
		name  string
		items []application.HighSchoolItem
		want  string
	}{
		{name: "nilの入力で[]になる", items: nil, want: `[]`},
		{
			name:  "id・name・csv_managedのみに変換する",
			items: []application.HighSchoolItem{{ID: 1, Name: "札幌高校", CSVManaged: true}},
			want:  `[{"id":1,"name":"札幌高校","csv_managed":true}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(toHighSchoolResponses(tt.items))
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(b) != tt.want {
				t.Errorf("toHighSchoolResponses() = %s, want %s", b, tt.want)
			}
		})
	}
}

func TestToGradeResponses(t *testing.T) {
	tests := []struct {
		name  string
		items []application.GradeItem
		want  string
	}{
		{name: "nilの入力で[]になる", items: nil, want: `[]`},
		{
			name:  "id・year・display_nameのみに変換する",
			items: []application.GradeItem{{ID: 1, Year: 2, DisplayName: "高２生"}},
			want:  `[{"id":1,"year":2,"display_name":"高２生"}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(toGradeResponses(tt.items))
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(b) != tt.want {
				t.Errorf("toGradeResponses() = %s, want %s", b, tt.want)
			}
		})
	}
}

func TestHighSchoolHandler_Index_BindFailure(t *testing.T) {
	failBinding(t)

	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/high_schools", NewHighSchoolHandler(mustClosedService(t)).Index)

	assertBindFailure(t, get(router, "/high_schools?prefecture_id=1"), errorCount)
}
