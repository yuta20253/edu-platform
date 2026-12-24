package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// fakeAddresses は、実在する住所IDの集合を持ち、呼び出しを記録する AddressDirectory の偽物です。
type fakeAddresses struct {
	existing map[uint]application.AddressView
	err      error
	exists   []uint
	finds    []uint
}

func (f *fakeAddresses) ExistsAddress(_ context.Context, id uint) (bool, error) {
	f.exists = append(f.exists, id)
	_, ok := f.existing[id]

	return ok && f.err == nil, f.err
}

func (f *fakeAddresses) FindAddressByID(
	_ context.Context, id uint,
) (application.AddressView, bool, error) {
	f.finds = append(f.finds, id)
	v, ok := f.existing[id]

	return v, ok, f.err
}

// fakeCurrentUsers は、CurrentUserReader の偽物です。
// 氏名・個人情報・住所・profile_completed は、DBの現在の値から FindProfileSummary で組み立て、
// ロール・高校・学年などの認証側の項目は base の値を返します。
type fakeCurrentUsers struct {
	tx        *gorm.DB
	addresses application.AddressDirectory
	base      application.CurrentUserView
	// failOn は、何回目の呼び出しを失敗させるか（1始まり）です。0なら失敗させません。
	failOn int
	calls  int
}

func (f *fakeCurrentUsers) FindCurrentUser(
	ctx context.Context, userID uint,
) (application.CurrentUserView, error) {
	f.calls++
	if f.calls == f.failOn {
		return application.CurrentUserView{}, errors.New("authentication down")
	}

	summary, err := application.FindProfileSummary(
		ctx, application.NewProfileAccountStore(f.tx), application.NewPersonalInfoStore(f.tx),
		f.addresses, userID,
	)
	if err != nil {
		return application.CurrentUserView{}, err
	}

	view := f.base
	view.ID = userID
	view.Name = summary.Name
	view.NameKana = summary.NameKana
	view.ProfileCompleted = summary.ProfileCompleted
	view.Address = summary.Address
	if summary.PersonalInfoID != nil {
		view.UserPersonalInfo = &application.PersonalInfoView{
			ID: *summary.PersonalInfoID, PhoneNumber: summary.PhoneNumber,
			Birthday: summary.Birthday, Gender: summary.Gender,
		}
	}

	return view, nil
}

// env は、ProfileHandler のテストで使うルーターと、その依存です。
type env struct {
	tx        *gorm.DB
	router    *gin.Engine
	handler   *ProfileHandler
	addresses *fakeAddresses
	users     *fakeCurrentUsers
	userID    uint
}

// patchPath は、テストのルーターのパスです。
const patchPath = "/api/v1/profile"

// newEnv は、生徒（高校・学年あり）としてログインしたユーザーのルーターを用意します。
// 住所は、addressID の1件だけが実在します。
func newEnv(t *testing.T) *env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.UserPersonalInfos)
	tx := testdb.Begin(t, db)

	e := &env{tx: tx}
	e.addresses = &fakeAddresses{existing: map[uint]application.AddressView{}}
	e.users = &fakeCurrentUsers{
		tx: tx, addresses: e.addresses,
		base: application.CurrentUserView{
			Email:      "a@example.com",
			UserRole:   application.UserRoleView{ID: 1, Name: "student"},
			HighSchool: &application.HighSchoolView{ID: 1, Name: "高校"},
			Grade:      &application.GradeView{ID: 1, Year: 1, DisplayName: "1年"},
		},
	}
	e.userID = insertUser(t, tx, nil)
	e.setHighSchoolAndGrade(t, insertGrade(t, e))

	e.handler = NewProfileHandler(
		tx, application.NewProfileAccountStore(tx), application.NewPersonalInfoStore(tx),
		e.addresses, e.users,
	)
	e.router = newRouter(e.userID, e.handler)

	return e
}

// newRouter は、userID でログインした状態で PATCH /api/v1/profile を処理するルーターを返します。
func newRouter(userID uint, h *ProfileHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.PATCH(patchPath, func(c *gin.Context) {
		user := currentuser.User{AccountID: userID, Role: "student"}
		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		c.Next()
	}, h.UpdateProfile)

	return router
}

// addAddress は、実在する住所を1件作って登録し、id を返します。
func (e *env) addAddress(t *testing.T) uint {
	t.Helper()

	prefName := "県" + testdb.Unique(t)
	prefID := testdb.Insert(t, e.tx, testdb.Prefectures, map[string]any{"name": prefName})
	id := testdb.Insert(t, e.tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
	e.addresses.existing[id] = application.AddressView{ID: id, PostalCode: "060-0001", City: "市"}

	return id
}

func insertUser(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	row := map[string]any{
		"email":              "u" + testdb.Unique(t) + "@example.com",
		"encrypted_password": "x",
		"jti":                testdb.Unique(t),
		"name":               "元の氏名",
		"name_kana":          "モトノシメイ",
	}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(t, tx, testdb.Users, row)
}

// patch は、PATCH /api/v1/profile を呼びます。
func (e *env) patch(body string) *httptest.ResponseRecorder {
	return patchTo(e.router, body)
}

func patchTo(router *gin.Engine, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, patchPath, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("レスポンスがJSONでない: %v（%q）", err, w.Body.String())
	}

	return m
}

// errorMessages は、レスポンスの errors 配列を文字列の配列で返します。
func errorMessages(t *testing.T, w *httptest.ResponseRecorder) []string {
	t.Helper()

	raw, _ := decode(t, w)["errors"].([]any)
	msgs := make([]string, 0, len(raw))
	for _, v := range raw {
		s, _ := v.(string)
		msgs = append(msgs, s)
	}

	return msgs
}

// validBody は、すべての検証を通る本文です。addressID が0なら住所を含めません。
func validBody(addressID uint) string {
	body := map[string]any{
		"name": "新しい氏名", "name_kana": "アタラシイシメイ", "gender": "female",
		"phone_number": "09012345678", "birthday": "2000-01-02",
	}
	if addressID != 0 {
		body["address_id"] = addressID
	}
	b, _ := json.Marshal(body)

	return string(b)
}

// userRow は、users のうち検証に使う列です。
type userRow struct {
	Name      string
	NameKana  string
	AddressID *uint
}

func (e *env) userRow(t *testing.T, id uint) userRow {
	t.Helper()

	var row userRow
	err := e.tx.Raw("SELECT name, name_kana, address_id FROM users WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		t.Fatalf("usersの行の取得に失敗しました: %v", err)
	}

	return row
}

// infoRow は、user_personal_infos のうち検証に使う列です。gender は整数のまま読みます。
type infoRow struct {
	ID          uint
	PhoneNumber *string
	Birthday    *time.Time
	Gender      *int
}

func (e *env) infoRows(t *testing.T, userID uint) []infoRow {
	t.Helper()

	var rows []infoRow
	err := e.tx.Raw(
		"SELECT id, phone_number, birthday, gender FROM user_personal_infos"+
			" WHERE user_id = ? ORDER BY id",
		userID,
	).Scan(&rows).Error
	if err != nil {
		t.Fatalf("user_personal_infosの行の取得に失敗しました: %v", err)
	}

	return rows
}

// insertGrade は、高校・学年を作って学年の id を返します。
func insertGrade(t *testing.T, e *env) uint {
	t.Helper()

	u := testdb.Unique(t)
	prefID := testdb.Insert(t, e.tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	schoolID := testdb.Insert(t, e.tx, testdb.HighSchools, map[string]any{
		"name": "高校" + u, "prefecture_id": prefID,
	})

	return testdb.Insert(t, e.tx, testdb.Grades, map[string]any{"high_school_id": schoolID, "year": 1})
}

// setHighSchoolAndGrade は、ユーザーの学年を gradeID、高校をその学年の高校にします。
func (e *env) setHighSchoolAndGrade(t *testing.T, gradeID uint) {
	t.Helper()

	err := e.tx.Exec("UPDATE users SET grade_id = ?, high_school_id = "+
		"(SELECT high_school_id FROM grades WHERE id = ?) WHERE id = ?",
		gradeID, gradeID, e.userID).Error
	if err != nil {
		t.Fatalf("usersの更新に失敗しました: %v", err)
	}
}

// clearHighSchool・clearGrade は、ユーザーの高校・学年を未設定にします。
func (e *env) clearHighSchool(t *testing.T) { t.Helper(); e.clearColumn(t, "high_school_id") }
func (e *env) clearGrade(t *testing.T)      { t.Helper(); e.clearColumn(t, "grade_id") }

func (e *env) clearColumn(t *testing.T, column string) {
	t.Helper()

	if err := e.tx.Exec("UPDATE users SET "+column+" = NULL WHERE id = ?", e.userID).Error; err != nil {
		t.Fatalf("usersの更新に失敗しました: %v", err)
	}
}

func itoa(id uint) string { return strconv.FormatUint(uint64(id), 10) }
