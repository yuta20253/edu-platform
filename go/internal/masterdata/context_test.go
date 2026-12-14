package masterdata_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// masterFixture は、高校・学年・住所を1件ずつ持つテストデータの識別子です。
type masterFixture struct {
	pref, school, grade, address uint
	city                         string
}

func setupMasters(t *testing.T, tx *gorm.DB) masterFixture {
	t.Helper()

	u := testdb.Unique(t)
	f := masterFixture{city: "市" + u}
	f.pref = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	f.school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": f.pref, "name": "高校" + u, "school_code": "S" + u,
	})
	f.grade = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": f.school, "year": 5,
	})
	f.address = testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": f.pref, "postal_code": "060-0001", "city": f.city, "town": "町",
	})

	return f
}

// delegationCase は、同じ操作を Context と Service で呼ぶ組です。
type delegationCase struct {
	name string
	call func() (any, error)
	want func() (any, error)
}

func delegationCases(
	ctx context.Context,
	c *masterdata.Context,
	svc *application.Service,
	f masterFixture,
) []delegationCase {
	return []delegationCase{
		{
			name: "FindHighSchools",
			call: func() (any, error) { return c.FindHighSchools(ctx, []uint{f.school}) },
			want: func() (any, error) { return svc.FindHighSchools(ctx, []uint{f.school}) },
		},
		{
			name: "FindGrades",
			call: func() (any, error) { return c.FindGrades(ctx, []uint{f.grade}) },
			want: func() (any, error) { return svc.FindGrades(ctx, []uint{f.grade}) },
		},
		{
			name: "FindGradesByHighSchoolID",
			call: func() (any, error) { return c.FindGradesByHighSchoolID(ctx, f.school) },
			want: func() (any, error) { return svc.FindGradesByHighSchoolID(ctx, f.school) },
		},
		{
			name: "FindGradeIDsByYear",
			call: func() (any, error) { return c.FindGradeIDsByYear(ctx, 5) },
			want: func() (any, error) { return svc.FindGradeIDsByYear(ctx, 5) },
		},
		{
			name: "FindAddresses",
			call: func() (any, error) { return c.FindAddresses(ctx, []uint{f.address}) },
			want: func() (any, error) { return svc.FindAddresses(ctx, []uint{f.address}) },
		},
		{
			name: "SearchAddressCandidates",
			call: func() (any, error) { return c.SearchAddressCandidates(ctx, f.pref, f.city, "") },
			want: func() (any, error) { return svc.SearchAddressCandidates(ctx, f.pref, f.city, "") },
		},
	}
}

func TestContext_DelegatesToService(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupMasters(t, tx)

	c := masterdata.NewContext(tx, discardLogger())
	tests := delegationCases(t.Context(), c, application.NewService(tx), f)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.call()
			if err != nil {
				t.Fatalf("Context.%s() error = %v, want nil", tt.name, err)
			}
			want, err := tt.want()
			if err != nil {
				t.Fatalf("Service.%s() error = %v, want nil", tt.name, err)
			}
			if reflect.ValueOf(got).Len() == 0 {
				t.Fatalf("Context.%s() = %#v, want 作成した行を含む結果", tt.name, got)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Context.%s() = %#v, want %#v", tt.name, got, want)
			}
		})
	}
}

// mustObserve は、6つの公開操作それぞれの結果に f の行が含まれるかを返します。
func mustObserve(
	ctx context.Context,
	t *testing.T,
	c *masterdata.Context,
	f masterFixture,
) map[string]bool {
	t.Helper()

	seen := map[string]bool{}
	check := func(name string, found bool, err error) {
		if err != nil {
			t.Fatalf("%s() error = %v, want nil", name, err)
		}
		seen[name] = found
	}

	schools, err := c.FindHighSchools(ctx, []uint{f.school})
	check("FindHighSchools", len(schools) == 1 && schools[0].ID == f.school, err)
	grades, err := c.FindGrades(ctx, []uint{f.grade})
	check("FindGrades", len(grades) == 1 && grades[0].ID == f.grade, err)
	grades, err = c.FindGradesByHighSchoolID(ctx, f.school)
	check("FindGradesByHighSchoolID", len(grades) == 1 && grades[0].ID == f.grade, err)
	gradeIDs, err := c.FindGradeIDsByYear(ctx, 5)
	check("FindGradeIDsByYear", slices.Contains(gradeIDs, f.grade), err)
	addresses, err := c.FindAddresses(ctx, []uint{f.address})
	check("FindAddresses", len(addresses) == 1 && addresses[0].ID == f.address, err)
	candidates, err := c.SearchAddressCandidates(ctx, f.pref, f.city, "")
	check("SearchAddressCandidates", len(candidates) == 1 && candidates[0].ID == f.address, err)

	return seen
}

// runAndRollback は、RunInTx で開始したトランザクションの中で f の行を作り、inTx を呼んでからロールバックします。
func runAndRollback(
	t *testing.T,
	db *gorm.DB,
	inTx func(ctx context.Context, f masterFixture),
) masterFixture {
	t.Helper()

	// fn から返してトランザクションをロールバックさせるためのエラー
	errRollback := errors.New("rollback")

	var f masterFixture
	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		f = setupMasters(t, tx)
		inTx(ctx, f)

		return errRollback // 行を残さないよう、常にロールバックする
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errRollback)
	}

	return f
}

func TestContext_UsesCallerTransaction(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	// Context にはトランザクションではなく通常の接続を渡す。ctx からトランザクションを引き継ぐことを確かめる
	c := masterdata.NewContext(db, discardLogger())

	runAndRollback(t, db, func(ctx context.Context, f masterFixture) {
		for name, found := range mustObserve(ctx, t, c, f) {
			if !found {
				t.Errorf("%s()の結果にトランザクション内で作成した未コミットの行が含まれません", name)
			}
		}
	})
}

func TestContext_RolledBackRowsAreNotVisible(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	c := masterdata.NewContext(db, discardLogger())

	f := runAndRollback(t, db, func(context.Context, masterFixture) {})

	for name, found := range mustObserve(t.Context(), t, c, f) {
		if found {
			t.Errorf("%s()の結果にロールバックした行が含まれます", name)
		}
	}
}

// 以降は、Context.RegisterRoutes 経由で4つのエンドポイントを検証する Integration Test です。

const (
	// テスト用の認証が通すヘッダー。値（ロール）は問わない
	authHeader = "Authorization"
	apiV1      = "/api/v1"
)

// requireAuthHeader は、認証ヘッダーが無ければ401で中断するテスト用の認証ミドルウェアです。
func requireAuthHeader(c *gin.Context) {
	if c.GetHeader(authHeader) == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errors": []string{"ログインしてください"}})

		return
	}

	c.Next()
}

// newAPIRouter は、ErrorHandler を登録し、Context.RegisterRoutes で4つのルートを /api/v1 へ登録したルーターを返します。
func newAPIRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(discardLogger()))
	masterdata.NewContext(db, discardLogger()).RegisterRoutes(router.Group(apiV1), requireAuthHeader)

	return router
}

// serve は、method・path のリクエストを投げます。role が空でなければ認証ヘッダーにその値を付けます。
func serve(router *gin.Engine, method, path, role string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, apiV1+path, nil)
	if role != "" {
		req.Header.Set(authHeader, "Bearer "+role)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func decodeArray(t *testing.T, w *httptest.ResponseRecorder) []map[string]any {
	t.Helper()

	var got []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("レスポンスをJSON配列として読めません: %v (status=%d, body=%q)", err, w.Code, w.Body.String())
	}

	return got
}

func idOf(v uint) float64 { return float64(v) }

// idsOf は、レスポンスの配列から id を順に取り出します。
func idsOf(items []map[string]any) []float64 {
	ids := make([]float64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item["id"].(float64))
	}

	return ids
}

func idPath(id uint) string { return strconv.FormatUint(uint64(id), 10) }

func TestContext_RegisterRoutes_Authentication(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupMasters(t, tx)
	router := newAPIRouter(t, tx)

	publicPaths := []string{
		"/prefectures",
		"/high_schools?prefecture_id=" + idPath(f.pref),
		"/high_schools/" + idPath(f.school) + "/grades",
	}
	addressPath := "/addresses?prefecture_id=" + idPath(f.pref)

	t.Run("認証なしの3つのエンドポイントは未認証で200を返す", func(t *testing.T) {
		for _, path := range publicPaths {
			if w := serve(router, http.MethodGet, path, ""); w.Code != http.StatusOK {
				t.Errorf("GET %s 未認証 status = %d, want %d", path, w.Code, http.StatusOK)
			}
		}
	})

	t.Run("GET /addresses は未認証で401を返す", func(t *testing.T) {
		w := serve(router, http.MethodGet, addressPath, "")

		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("GET /addresses は認証済みならロールを問わず200を返す", func(t *testing.T) {
		for _, role := range []string{"student", "teacher", "admin"} {
			if w := serve(router, http.MethodGet, addressPath, role); w.Code != http.StatusOK {
				t.Errorf("role=%s status = %d, want %d", role, w.Code, http.StatusOK)
			}
		}
	})

	t.Run("認証なしの3つのエンドポイントは、ロールによって結果が変わらない", func(t *testing.T) {
		for _, path := range publicPaths {
			want := serve(router, http.MethodGet, path, "").Body.String()
			for _, role := range []string{"student", "teacher", "admin"} {
				if got := serve(router, http.MethodGet, path, role).Body.String(); got != want {
					t.Errorf("GET %s role=%s body = %q, want %q", path, role, got, want)
				}
			}
		}
	})

	t.Run("GETのため、CSRFトークンなしでも成功する", func(t *testing.T) {
		for _, path := range append([]string{addressPath}, publicPaths...) {
			req := httptest.NewRequest(http.MethodGet, apiV1+path, nil)
			req.Header.Set(authHeader, "Bearer student")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("GET %s status = %d, want %d", path, w.Code, http.StatusOK)
			}
		}
	})
}

func TestContext_RegisterRoutes_Routes(t *testing.T) {
	db := testdb.Open(t)
	router := newAPIRouter(t, db)

	t.Run("4つのエンドポイントのみが登録される", func(t *testing.T) {
		var got []string
		for _, r := range router.Routes() {
			got = append(got, r.Method+" "+r.Path)
		}
		slices.Sort(got)

		want := []string{
			"GET /api/v1/addresses",
			"GET /api/v1/high_schools",
			"GET /api/v1/high_schools/:id/grades",
			"GET /api/v1/prefectures",
		}
		if !slices.Equal(got, want) {
			t.Errorf("routes = %v, want %v", got, want)
		}
	})

	t.Run("一覧にない経路は404になる", func(t *testing.T) {
		tests := []struct{ method, path string }{
			{http.MethodGet, "/high_schools/1"},
			{http.MethodPost, "/high_schools"},
		}

		for _, tt := range tests {
			if w := serve(router, tt.method, tt.path, "admin"); w.Code != http.StatusNotFound {
				t.Errorf("%s %s status = %d, want %d", tt.method, tt.path, w.Code, http.StatusNotFound)
			}
		}
	})

	t.Run("authは住所検索にのみ適用される", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		var calledPaths []string
		auth := func(c *gin.Context) {
			calledPaths = append(calledPaths, c.FullPath())
			c.Next()
		}
		r := gin.New()
		masterdata.NewContext(db, discardLogger()).RegisterRoutes(r.Group(apiV1), auth)

		for _, path := range []string{
			"/prefectures", "/high_schools", "/high_schools/1/grades", "/addresses?prefecture_id=1",
		} {
			serve(r, http.MethodGet, path, "")
		}

		if want := []string{"/api/v1/addresses"}; !slices.Equal(calledPaths, want) {
			t.Errorf("authが呼ばれたルート = %v, want %v", calledPaths, want)
		}
	})
}

func TestContext_Endpoints_Prefectures(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupMasters(t, tx)
	other := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "別県" + testdb.Unique(t)})

	got := idsOf(decodeArray(t, serve(newAPIRouter(t, tx), http.MethodGet, "/prefectures", "")))

	for _, id := range []uint{f.pref, other} {
		if !slices.Contains(got, idOf(id)) {
			t.Errorf("GET /prefectures の結果 %v に都道府県%dが含まれません", got, id)
		}
	}
}

func TestContext_Endpoints_Addresses(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	u := testdb.Unique(t)
	pref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	otherPref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "別県" + u})
	insert := func(prefID uint, city, town string, extra map[string]any) uint {
		values := map[string]any{
			"prefecture_id": prefID, "postal_code": "060-0001", "city": city, "town": town,
		}
		maps.Copy(values, extra)

		return testdb.Insert(t, tx, testdb.Addresses, values)
	}
	chuo := insert(pref, "札幌市中央区"+u, "北一条西", nil)
	kita := insert(pref, "札幌市北区"+u, "北七条西", nil)
	deleted := insert(pref, "札幌市中央区"+u, "北一条西", map[string]any{"deleted_at": time.Now().UTC()})
	insert(otherPref, "札幌市中央区"+u, "北一条西", nil)
	router := newAPIRouter(t, tx)
	byPref := "prefecture_id=" + idPath(pref)

	tests := []struct {
		name  string
		query string
		want  []float64
	}{
		{name: "都道府県で絞り込める", query: byPref, want: []float64{idOf(chuo), idOf(kita)}},
		{name: "市区町村が部分一致で絞り込める", query: byPref + "&city=中央区" + u, want: []float64{idOf(chuo)}},
		{name: "町域が部分一致で絞り込める", query: byPref + "&town=七条", want: []float64{idOf(kita)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serve(router, http.MethodGet, "/addresses?"+tt.query, "student")

			got := idsOf(decodeArray(t, w))
			slices.Sort(got)
			slices.Sort(tt.want)
			if w.Code != http.StatusOK || !slices.Equal(got, tt.want) {
				t.Errorf("status = %d, ids = %v, want 200, %v", w.Code, got, tt.want)
			}
		})
	}

	t.Run("論理削除済みの住所が結果に含まれない", func(t *testing.T) {
		w := serve(router, http.MethodGet, "/addresses?"+byPref, "student")
		got := idsOf(decodeArray(t, w))

		if slices.Contains(got, idOf(deleted)) {
			t.Errorf("結果 %v に論理削除済みの住所%dが含まれます", got, deleted)
		}
	})
}

func TestContext_Endpoints_HighSchools(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)
	u := testdb.Unique(t)
	pref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	otherPref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "別県" + u})
	// 作成順と名前順が一致しないよう、名前の降順で作成する
	var created []uint
	for i := 20; i >= 0; i-- {
		created = append(created, testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
			"prefecture_id": pref, "name": fmt.Sprintf("高校%02d", i),
		}))
	}
	slices.Reverse(created) // 名前の昇順（高校00〜高校20）
	testdb.Insert(t, tx, testdb.HighSchools, map[string]any{"prefecture_id": otherPref, "name": "別高校"})
	router := newAPIRouter(t, tx)
	byPref := "/high_schools?prefecture_id=" + idPath(pref)

	t.Run("21件該当する場合に、名前順の先頭20件しか返らない", func(t *testing.T) {
		got := idsOf(decodeArray(t, serve(router, http.MethodGet, byPref, "")))

		want := make([]float64, 0, 20)
		for _, id := range created[:20] {
			want = append(want, idOf(id))
		}
		if !slices.Equal(got, want) {
			t.Errorf("ids = %v, want 名前順の先頭20件 %v", got, want)
		}
	})

	t.Run("都道府県で絞り込め、他の都道府県の高校を含まない", func(t *testing.T) {
		w := serve(router, http.MethodGet, "/high_schools?prefecture_id="+idPath(otherPref), "")
		got := decodeArray(t, w)

		if len(got) != 1 || got[0]["name"] != "別高校" {
			t.Errorf("response = %v, want 別高校の1件", got)
		}
	})

	t.Run("キーワードが部分一致で絞り込める", func(t *testing.T) {
		got := idsOf(decodeArray(t, serve(router, http.MethodGet, byPref+"&keyword=校20", "")))

		if want := []float64{idOf(created[20])}; !slices.Equal(got, want) {
			t.Errorf("ids = %v, want %v", got, want)
		}
	})

	t.Run("prefecture_idを指定しないと空の配列が返る", func(t *testing.T) {
		w := serve(router, http.MethodGet, "/high_schools", "")

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})
}

// TestContext_Endpoints_MaxUintID は、ParseID が返す uint の最大値を、DB経路へ実際に渡したときの挙動を確かめます。
func TestContext_Endpoints_MaxUintID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
	tx := testdb.Begin(t, db)
	setupMasters(t, tx)
	router := newAPIRouter(t, tx)
	const maxUint = "18446744073709551615"

	tests := []struct {
		name string
		path string
	}{
		{name: "高校の学年一覧", path: "/high_schools/" + maxUint + "/grades"},
		{name: "高校検索", path: "/high_schools?prefecture_id=" + maxUint},
		{name: "住所検索", path: "/addresses?prefecture_id=" + maxUint},
	}

	for _, tt := range tests {
		t.Run(tt.name+"：uintの最大値は200で空の配列になる", func(t *testing.T) {
			w := serve(router, http.MethodGet, tt.path, "student")

			if w.Code != http.StatusOK || w.Body.String() != "[]" {
				t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
			}
		})
	}
}

func TestContext_Endpoints_Grades(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupMasters(t, tx) // 年次5（新高１生）の学年を1件持つ
	over := testdb.Insert(t, tx, testdb.Grades, map[string]any{"high_school_id": f.school, "year": 8})
	under := testdb.Insert(t, tx, testdb.Grades,
		map[string]any{"high_school_id": f.school, "year": -9})
	router := newAPIRouter(t, tx)

	t.Run("学年が取得でき、display_nameが年次に対応し、範囲外は「不明」になる", func(t *testing.T) {
		w := serve(router, http.MethodGet, "/high_schools/"+idPath(f.school)+"/grades", "")
		got := decodeArray(t, w)

		displayNames := map[float64]string{}
		for _, item := range got {
			displayNames[item["id"].(float64)] = item["display_name"].(string)
		}
		want := map[float64]string{idOf(f.grade): "新高１生", idOf(over): "不明", idOf(under): "不明"}
		if !reflect.DeepEqual(displayNames, want) {
			t.Errorf("display_name = %v, want %v", displayNames, want)
		}
	})

	t.Run("存在しない高校の識別子で空の配列が返る", func(t *testing.T) {
		w := serve(router, http.MethodGet, "/high_schools/"+idPath(f.school+1_000_000)+"/grades", "")

		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), http.StatusOK, "[]")
		}
	})
}
