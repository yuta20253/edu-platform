package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

const internalErrorBody = `{"errors":["internal server error"]}`

// newTestRouter は、ErrorHandler を登録した Gin のルーターを返します。
// errorCount には、各リクエストで Handler が c.Error に積んだ件数が入ります。
func newTestRouter(t *testing.T, errorCount *int) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Next()
		*errorCount = len(c.Errors)
	})
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))

	return router
}

func get(router *gin.Engine, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))

	return w
}

// mustClosedService は、接続を閉じたDBに接続した Service を返します。DBアクセスが必ず失敗します。
func mustClosedService(t *testing.T) *application.Service {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return application.NewService(db)
}

func mustDecode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("レスポンスをJSONとして読めません: %v (body=%q)", err, w.Body.String())
	}

	return v
}

func mustBegin(t *testing.T, tables ...testdb.Table) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, tables...)

	return testdb.Begin(t, db)
}

func TestPrefectureHandler_Index(t *testing.T) {
	tx := mustBegin(t, testdb.Prefectures)
	name := "県" + testdb.Unique(t)
	id := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})

	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/prefectures", NewPrefectureHandler(application.NewService(tx)).Index)

	t.Run("最上位がJSON配列で200が返り、作成した都道府県がidとnameのみで含まれる", func(t *testing.T) {
		w := get(router, "/prefectures")

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body=%q)", w.Code, http.StatusOK, w.Body.String())
		}

		// 最上位が配列でなければ、配列型へのデコードに失敗する
		got := mustDecode[[]map[string]any](t, w)
		for _, item := range got {
			if item["id"] != float64(id) {
				continue
			}
			if len(item) != 2 || item["name"] != name {
				t.Errorf("item = %v, want id・nameのみ（name=%q）", item, name)
			}

			return
		}
		t.Errorf("レスポンス %v に id=%d の都道府県が含まれません", got, id)
	})

	t.Run("操作者を取得しない（context に値があってもなくても結果が同一になる）", func(t *testing.T) {
		type operatorKey struct{}
		withOperator := newTestRouter(t, &errorCount)
		withOperator.Use(func(c *gin.Context) {
			// Middleware が current user を格納した状態を模し、context に操作者らしき値を入れる
			ctx := context.WithValue(c.Request.Context(), operatorKey{}, "student")
			c.Request = c.Request.WithContext(ctx)
		})
		withOperator.GET("/prefectures", NewPrefectureHandler(application.NewService(tx)).Index)

		without := get(router, "/prefectures")
		with := get(withOperator, "/prefectures")

		if without.Code != http.StatusOK || with.Code != without.Code ||
			with.Body.String() != without.Body.String() {
			t.Errorf("操作者なし: status = %d, 操作者あり: status = %d, 本文が一致しない（同一であるべき）",
				without.Code, with.Code)
		}
	})
}

func TestPrefectureHandler_Index_DBError(t *testing.T) {
	var errorCount int
	router := newTestRouter(t, &errorCount)
	router.GET("/prefectures", NewPrefectureHandler(mustClosedService(t)).Index)

	w := get(router, "/prefectures")

	if w.Code != http.StatusInternalServerError || w.Body.String() != internalErrorBody {
		t.Errorf("status = %d, body = %q, want %d, %q",
			w.Code, w.Body.String(), http.StatusInternalServerError, internalErrorBody)
	}
	if errorCount != 1 {
		t.Errorf("c.Errorの件数 = %d, want 1", errorCount)
	}
}

func TestPrefectureHandler_Index_DoesNotRespondErrorByItself(t *testing.T) {
	// ErrorHandler を登録しないルーターでは、Handler が c.Error のみを行えば本文は空になる
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/prefectures", NewPrefectureHandler(mustClosedService(t)).Index)

	w := get(router, "/prefectures")

	if w.Body.Len() != 0 {
		t.Errorf("body = %q, want 空（Handler自身でc.JSONしない）", w.Body.String())
	}
}

func TestToPrefectureResponses(t *testing.T) {
	tests := []struct {
		name  string
		items []application.PrefectureItem
		want  string
	}{
		{name: "nilの入力で[]になる", items: nil, want: `[]`},
		{name: "空の入力で[]になる", items: []application.PrefectureItem{}, want: `[]`},
		{
			name:  "idとnameのみに変換する",
			items: []application.PrefectureItem{{ID: 1, Name: "北海道"}},
			want:  `[{"id":1,"name":"北海道"}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(toPrefectureResponses(tt.items))
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(b) != tt.want {
				t.Errorf("toPrefectureResponses() = %s, want %s", b, tt.want)
			}
		})
	}
}

// failingValidator は、常にエラーを返す binding.StructValidator です。
type failingValidator struct{}

func (failingValidator) ValidateStruct(any) error { return errors.New("検証に失敗しました") }

func (failingValidator) Engine() any { return nil }

// failBinding は、このテストの間、ShouldBindQuery が必ず失敗するように Gin のグローバルな検証を差し替えます。
// グローバルを書き換えるため、使うテストでは t.Parallel を呼びません。
func failBinding(t *testing.T) {
	t.Helper()

	orig := binding.Validator
	binding.Validator = failingValidator{}
	t.Cleanup(func() { binding.Validator = orig })
}

// assertBindFailure は、バインド失敗が422・ErrorHandler 経由の本文・c.Error 1回で返ることを確かめます。
// service は閉じたDBの Service を渡すため、検索まで進めば500になり、ここで検知できます。
func assertBindFailure(t *testing.T, w *httptest.ResponseRecorder, errorCount int) {
	t.Helper()

	const want = `{"errors":["validation failed: 1 field(s)"],` +
		`"fields":[{"field":"","message":"検証に失敗しました"}]}`
	if w.Code != http.StatusUnprocessableEntity || w.Body.String() != want {
		t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(),
			http.StatusUnprocessableEntity, want)
	}
	if errorCount != 1 {
		t.Errorf("c.Errorの件数 = %d, want 1", errorCount)
	}
}
