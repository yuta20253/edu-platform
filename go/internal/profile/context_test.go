package profile_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// fakeCurrentUsers は、CurrentUserReader の偽物です。決めた CurrentUserView を返します。
type fakeCurrentUsers struct {
	view  application.CurrentUserView
	calls int
}

func (f *fakeCurrentUsers) FindCurrentUser(
	_ context.Context, userID uint,
) (profile.CurrentUserView, error) {
	f.calls++
	view := f.view
	view.ID = userID

	return view, nil
}

func newContext(db *gorm.DB, users profile.CurrentUserReader) *profile.Context {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return profile.NewContext(db, masterdata.NewContext(db, logger), users)
}

func mustBegin(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.UserPersonalInfos, testdb.Addresses)

	return testdb.Begin(t, db)
}

// insertUser は、高校・学年を持つユーザーを挿入して id を返します。
// 高校・学年の有無は、更新前の検証で users の行から読むため、既定で設定します。
func insertUser(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	u := testdb.Unique(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	schoolID := testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + u, "prefecture_id": prefID,
	})
	gradeID := testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": schoolID, "year": 1,
	})

	row := map[string]any{
		"email": "u" + u + "@example.com", "encrypted_password": "x",
		"jti": testdb.Unique(t), "name": "氏名", "name_kana": "シメイ",
		"high_school_id": schoolID, "grade_id": gradeID,
	}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(t, tx, testdb.Users, row)
}

func TestNewContext_Wires(t *testing.T) {
	tx := mustBegin(t)
	prefName := "県" + testdb.Unique(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": prefName})
	addressID := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
	userID := insertUser(t, tx, map[string]any{"address_id": addressID})

	c := newContext(tx, &fakeCurrentUsers{})

	// masterdata の住所を、本Contextの AddressDirectory 経由で読めること
	got, err := c.FindProfileSummary(context.Background(), userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}
	if got.Address == nil || got.Address.ID != addressID ||
		got.Address.PrefectureName == nil || *got.Address.PrefectureName != prefName {
		t.Errorf("Address = %+v, want masterdata の住所（都道府県名 %q）", got.Address, prefName)
	}

	// ルートが登録され、Handlerに CurrentUserReader が渡っていること
	gin.SetMode(gin.TestMode)
	users := &fakeCurrentUsers{}
	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	newContext(tx, users).RegisterRoutes(router.Group("/api/v1"), asUser(userID))
	body := `{"name":"a","name_kana":"ア","gender":"male"}`

	if w := patch(router, body, true); w.Code != http.StatusOK || users.calls != 2 {
		t.Errorf("status = %d, FindCurrentUser = %d回, want 200, 2回（%s）",
			w.Code, users.calls, w.Body.String())
	}
}

func TestContext_FindProfileSummary_Delegates(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, map[string]any{"name": "山田", "name_kana": "ヤマダ"})
	infoID := testdb.Insert(t, tx, testdb.UserPersonalInfos, map[string]any{
		"user_id": userID, "phone_number": "0312345678", "birthday": "2001-02-03", "gender": 1,
	})
	c := newContext(tx, &fakeCurrentUsers{})

	got, err := c.FindProfileSummary(context.Background(), userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}

	if got.Name != "山田" || got.NameKana != "ヤマダ" || got.PersonalInfoID == nil ||
		*got.PersonalInfoID != infoID || got.PhoneNumber == nil || *got.PhoneNumber != "0312345678" ||
		got.Birthday == nil || got.Birthday.Format(time.DateOnly) != "2001-02-03" ||
		got.Gender == nil || *got.Gender != "female" || got.Address != nil || got.ProfileCompleted {
		t.Errorf("FindProfileSummary() = %+v", got)
	}

	if _, err := c.FindProfileSummary(context.Background(), 4000000000); err == nil {
		t.Error("存在しないユーザーで error = nil, want エラー")
	}
}

// asUser は、userID でログイン済みにするMiddlewareです。Authorization ヘッダーが無ければ401にします。
func asUser(userID uint) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errors": []string{"ログインしてください"}})

			return
		}

		user := currentuser.User{AccountID: userID, Role: "student"}
		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		c.Next()
	}
}

func patch(router *gin.Engine, body string, authenticated bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if authenticated {
		req.Header.Set("Authorization", "Bearer token")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestContext_RegisterRoutes_RequiresAuth(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	users := &fakeCurrentUsers{view: application.CurrentUserView{
		UserRole:   application.UserRoleView{ID: 1, Name: "student"},
		HighSchool: &application.HighSchoolView{ID: 1, Name: "高校"},
		Grade:      &application.GradeView{ID: 1, Year: 1, DisplayName: "1年"},
	}}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	newContext(tx, users).RegisterRoutes(router.Group("/api/v1"), asUser(userID))
	body := `{"name":"新","name_kana":"シン","gender":"other"}`

	t.Run("未認証は401で、Handlerに届かない", func(t *testing.T) {
		if w := patch(router, body, false); w.Code != http.StatusUnauthorized || users.calls != 0 {
			t.Errorf("status = %d, FindCurrentUser = %d回, want 401, 0回", w.Code, users.calls)
		}
	})

	t.Run("認証済みはProfileHandlerに届く", func(t *testing.T) {
		w := patch(router, body, true)

		if w.Code != http.StatusOK || users.calls == 0 {
			t.Errorf("status = %d, FindCurrentUser = %d回, want 200（%s）",
				w.Code, users.calls, w.Body.String())
		}
	})
}

func TestTypeAliases_AreReexported(t *testing.T) {
	pairs := []struct {
		name         string
		alias, mount reflect.Type
	}{
		{"ProfileSummary", reflect.TypeFor[profile.ProfileSummary](),
			reflect.TypeFor[application.ProfileSummary]()},
		{"AddressView", reflect.TypeFor[profile.AddressView](),
			reflect.TypeFor[application.AddressView]()},
		{"CurrentUserReader", reflect.TypeFor[profile.CurrentUserReader](),
			reflect.TypeFor[application.CurrentUserReader]()},
		{"CurrentUserView", reflect.TypeFor[profile.CurrentUserView](),
			reflect.TypeFor[application.CurrentUserView]()},
		{"PersonalInfoView", reflect.TypeFor[profile.PersonalInfoView](),
			reflect.TypeFor[application.PersonalInfoView]()},
		{"TeacherPermissionView", reflect.TypeFor[profile.TeacherPermissionView](),
			reflect.TypeFor[application.TeacherPermissionView]()},
		{"UserRoleView", reflect.TypeFor[profile.UserRoleView](),
			reflect.TypeFor[application.UserRoleView]()},
		{"HighSchoolView", reflect.TypeFor[profile.HighSchoolView](),
			reflect.TypeFor[application.HighSchoolView]()},
		{"GradeView", reflect.TypeFor[profile.GradeView](), reflect.TypeFor[application.GradeView]()},
	}

	for _, p := range pairs {
		if p.alias != p.mount {
			t.Errorf("%s は application の型の別名ではありません（%v と %v）", p.name, p.alias, p.mount)
		}
	}
}

// decodeUser は、レスポンスの user オブジェクトを返します。
func decodeUser(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("レスポンスがJSONでない: %v（%q）", err, w.Body.String())
	}

	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatalf("user = %v, want オブジェクト", body["user"])
	}

	return user
}
