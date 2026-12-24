package handler

import (
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestProfileHandler_UpdateProfile_OK(t *testing.T) {
	e := newEnv(t)
	addressID := e.addAddress(t)

	w := e.patch(validBody(addressID))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	body := decode(t, w)
	if len(body) != 1 {
		t.Fatalf("最上位のキー = %v, want userのみ", body)
	}
	user, _ := body["user"].(map[string]any)

	keys := []string{
		"id", "name", "name_kana", "email", "profile_completed", "account_linked",
		"user_personal_info", "teacher_permission", "user_role", "high_school", "address", "grade",
	}
	for _, k := range keys {
		if _, ok := user[k]; !ok {
			t.Errorf("userにキー%sがありません", k)
		}
	}
	if len(user) != len(keys) {
		t.Errorf("userのキー数 = %d, want %d", len(user), len(keys))
	}

	info, _ := user["user_personal_info"].(map[string]any)
	role, _ := user["user_role"].(map[string]any)
	if user["id"] != float64(e.userID) || user["name"] != "新しい氏名" ||
		user["name_kana"] != "アタラシイシメイ" || user["email"] != "a@example.com" ||
		user["profile_completed"] != true || role["name"] != "student" ||
		info["phone_number"] != "09012345678" || info["birthday"] != "2000-01-02" ||
		info["gender"] != "female" {
		t.Errorf("user = %v", user)
	}

	// 認証側の項目は、CurrentUserReader の戻り値がそのまま入り、nilは null になる
	if v, ok := user["teacher_permission"]; !ok || v != nil {
		t.Errorf("teacher_permission = %v, want null", v)
	}
	if v, ok := user["account_linked"]; !ok || v != nil {
		t.Errorf("account_linked = %v, want null", v)
	}
	if e.users.calls != 2 {
		t.Errorf("FindCurrentUser の呼び出し = %d回, want 2回（更新前と更新後）", e.users.calls)
	}
}

func TestProfileHandler_UpdateProfile_Unauthenticated(t *testing.T) {
	e := newEnv(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.PATCH(patchPath, e.handler.UpdateProfile)

	w := patchTo(router, validBody(0))

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
	if e.users.calls != 0 {
		t.Errorf("FindCurrentUser の呼び出し = %d回, want 0回", e.users.calls)
	}
}

func TestProfileHandler_UpdateProfile_CurrentUserFails(t *testing.T) {
	t.Run("更新前の取得の失敗は500で、更新しない", func(t *testing.T) {
		e := newEnv(t)
		e.users.failOn = 1

		w := e.patch(validBody(0))

		if w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", w.Code)
		}
		if got := e.userRow(t, e.userID).Name; got != "元の氏名" {
			t.Errorf("name = %q, want 更新されない", got)
		}
	})

	t.Run("更新後の取得の失敗は500", func(t *testing.T) {
		e := newEnv(t)
		e.users.failOn = 2

		w := e.patch(validBody(0))

		if w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", w.Code)
		}
	})
}

func TestProfileHandler_UpdateProfile_AllErrorsInOrder(t *testing.T) {
	e := newEnv(t)

	w := e.patch(`{"name":"","name_kana":"ひらがな","phone_number":"123","gender":"x",` +
		`"address_id":99999,"birthday":"2999-01-01"}`)

	want := []string{
		"氏名を入力してください", "氏名カナはカタカナで入力してください", "電話番号が不正です",
		"性別は一覧にありません", "住所が不正です。", "生年月日は未来日付にできません。",
	}
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422（%s）", w.Code, w.Body.String())
	}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("errors = %v, want %v", got, want)
	}
	if e.users.calls != 0 {
		t.Errorf("検証に失敗したのに FindCurrentUser が %d回呼ばれました", e.users.calls)
	}
	if got := e.userRow(t, e.userID).Name; got != "元の氏名" {
		t.Errorf("name = %q, want 更新されない", got)
	}
}

func TestProfileHandler_UpdateProfile_BlankNames(t *testing.T) {
	e := newEnv(t)

	for _, tt := range []struct{ name, body string }{
		{name: "半角空白", body: `{"name":"  ","name_kana":"  ","gender":"male"}`},
		{name: "全角空白", body: `{"name":"　","name_kana":"　","gender":"male"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := e.patch(tt.body)

			want := []string{"氏名を入力してください", "氏名カナを入力してください"}
			if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
				t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
			}
		})
	}
}

func TestProfileHandler_UpdateProfile_BlankNameKanaMessages(t *testing.T) {
	e := newEnv(t)

	for _, tt := range []struct {
		name, kana string
		want       []string
	}{
		{name: "空文字は2件", kana: ``,
			want: []string{"氏名カナを入力してください", "氏名カナはカタカナで入力してください"}},
		{name: "ノーブレークスペースだけは2件", kana: `\u00a0`,
			want: []string{"氏名カナを入力してください", "氏名カナはカタカナで入力してください"}},
		{name: "半角空白だけは1件", kana: ` `, want: []string{"氏名カナを入力してください"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := e.patch(`{"name":"a","name_kana":"` + tt.kana + `","gender":"male"}`)

			if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), tt.want) {
				t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), tt.want)
			}
		})
	}
}

func TestProfileHandler_UpdateProfile_NameKanaTooLong(t *testing.T) {
	tooLong := strings.Repeat("ア", 101)

	t.Run("101文字は422", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":"a","name_kana":"` + tooLong + `","gender":"male"}`)

		want := []string{"氏名カナは100文字以内で入力してください"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
		}
	})

	t.Run("100文字は成功", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":"a","name_kana":"` + strings.Repeat("ア", 100) + `","gender":"male"}`)

		if w.Code != http.StatusOK {
			t.Errorf("status = %d, want 200（%s）", w.Code, w.Body.String())
		}
	})

	t.Run("他に不正があるときは返らない", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":"a","name_kana":"` + tooLong + `","gender":"x"}`)

		want := []string{"性別は一覧にありません"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
		}
	})
}

func TestProfileHandler_UpdateProfile_UserRules(t *testing.T) {
	t.Run("高校が無い教員・生徒", testUserRulesHighSchool)
	t.Run("学年が無い生徒", testUserRulesGrade)
	t.Run("学級と学年が合わない", testUserRulesSchoolClassMismatch)
	t.Run("高校・学年・学級が同時に不正なら、この順に全件", testUserRulesAll)
	t.Run("管理者には高校・学年の検証が適用されない", testUserRulesAdmin)
	t.Run("氏名カナの長さと同時に失敗したら、長さが先", testUserRulesAfterNameKanaLength)
	t.Run("高校・学年の有無は users の行で決まる（FindCurrentUser の結果は見ない）", testUserRulesFromUsersRow)
}

// testUserRulesFromUsersRow は、高校・学年の有無を users の行の列だけで判定することを確かめます。
// ロールは認証 Context の事実なので FindCurrentUser から読みますが、高校・学年は
// 学年・学級と同じ users の行から読みます（同じ事実を2か所から読まない）。
func testUserRulesFromUsersRow(t *testing.T) {
	// users の行に高校・学年が無ければ、FindCurrentUser が返していても不正
	e := newEnv(t)
	e.clearHighSchool(t)
	e.clearGrade(t)
	assertUnprocessable(t, e, "高校を入力してください", "学年を入力してください")

	// users の行に高校・学年があれば、FindCurrentUser が返さなくても更新できる
	e = newEnv(t)
	e.users.base.HighSchool = nil
	e.users.base.Grade = nil

	if w := e.patch(validBody(0)); w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
}

func assertUnprocessable(t *testing.T, e *env, want ...string) {
	t.Helper()

	w := e.patch(validBody(0))
	if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
		t.Errorf("status = %d, errors = %v, want 422, %v（%s）",
			w.Code, errorMessages(t, w), want, w.Body.String())
	}
	if e.users.calls != 1 {
		t.Errorf("FindCurrentUser の呼び出し = %d回, want 1回（更新前だけ）", e.users.calls)
	}
	if got := e.userRow(t, e.userID).Name; got != "元の氏名" {
		t.Errorf("name = %q, want 更新されない", got)
	}
}

func testUserRulesHighSchool(t *testing.T) {
	for _, role := range []string{"teacher", "student"} {
		e := newEnv(t)
		e.users.base.UserRole.Name = role
		e.clearHighSchool(t)

		assertUnprocessable(t, e, "高校を入力してください")
	}
}

func testUserRulesGrade(t *testing.T) {
	e := newEnv(t)
	e.clearGrade(t)

	assertUnprocessable(t, e, "学年を入力してください")

	// 教員は学年が無くても更新できる
	e = newEnv(t)
	e.users.base.UserRole.Name = "teacher"
	e.clearGrade(t)

	if w := e.patch(validBody(0)); w.Code != http.StatusOK {
		t.Errorf("教員: status = %d, want 200（%s）", w.Code, w.Body.String())
	}
}

func testUserRulesSchoolClassMismatch(t *testing.T) {
	e := newEnv(t)
	grade1, grade2 := insertGrade(t, e), insertGrade(t, e)
	setGradeAndClass(t, e, grade1, grade2)

	assertUnprocessable(t, e, "学級の学年が一致しません")

	// 一致すれば更新できる
	if err := e.tx.Exec("UPDATE users SET grade_id = ? WHERE id = ?", grade2, e.userID).
		Error; err != nil {
		t.Fatalf("usersの更新に失敗しました: %v", err)
	}
	if w := e.patch(validBody(0)); w.Code != http.StatusOK {
		t.Errorf("一致: status = %d, want 200（%s）", w.Code, w.Body.String())
	}
}

// setGradeAndClass は、ユーザーの学年を userGrade、学級を classGrade の学年に属する学級にします。
func setGradeAndClass(t *testing.T, e *env, userGrade, classGrade uint) {
	t.Helper()

	classID := testdb.Insert(t, e.tx, testdb.SchoolClasses, map[string]any{
		"grade_id": classGrade, "name": "組",
	})
	err := e.tx.Exec("UPDATE users SET grade_id = ?, school_class_id = ? WHERE id = ?",
		userGrade, classID, e.userID).Error
	if err != nil {
		t.Fatalf("usersの更新に失敗しました: %v", err)
	}
}

func testUserRulesAll(t *testing.T) {
	// 学年が無ければ、学級と学年の一致は判定しない（同じ行の事実なので、学年なしと不一致は同時に起きない）。
	// そのため、学年は設定したまま、高校なし・学級の学年の不一致を同時に起こす。
	e := newEnv(t)
	grade1, grade2 := insertGrade(t, e), insertGrade(t, e)
	setGradeAndClass(t, e, grade1, grade2)
	e.clearHighSchool(t)

	assertUnprocessable(t, e, "高校を入力してください", "学級の学年が一致しません")

	// 学年が無ければ、「学年を入力してください」だけで、学級の学年の不一致は出ない
	e = newEnv(t)
	setGradeAndClass(t, e, insertGrade(t, e), insertGrade(t, e))
	e.clearHighSchool(t)
	e.clearGrade(t)

	assertUnprocessable(t, e, "高校を入力してください", "学年を入力してください")
}

func testUserRulesAdmin(t *testing.T) {
	e := newEnv(t)
	e.users.base.UserRole.Name = "admin"
	e.clearHighSchool(t)
	e.clearGrade(t)

	if w := e.patch(validBody(0)); w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
}

func testUserRulesAfterNameKanaLength(t *testing.T) {
	e := newEnv(t)
	e.clearHighSchool(t)

	w := e.patch(`{"name":"a","name_kana":"` + strings.Repeat("ア", 101) + `","gender":"male"}`)

	want := []string{"氏名カナは100文字以内で入力してください", "高校を入力してください"}
	if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
		t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
	}
}

func TestProfileHandler_UpdateProfile_BirthdayJST(t *testing.T) {
	utc := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatalf("時刻の解析に失敗しました: %v", err)
		}

		return v
	}

	tests := []struct {
		name     string
		now      time.Time
		birthday string
		want     int
	}{
		// UTCでは12/22の16:30、日本時間では12/23の01:30
		{"日本時間の今日（UTCでは前日）", utc("2026-12-22T16:30:00Z"), "2026-12-23", http.StatusOK},
		{"日本時間の翌日（UTCでは当日）", utc("2026-12-22T16:30:00Z"), "2026-12-24", 422},
		{"UTCの今日は日本時間の昨日より前ではない", utc("2026-12-22T16:30:00Z"), "2026-12-22", 200},
		// 日本時間の12/22 23:59:59
		{"日本時間の日付が変わる直前", utc("2026-12-22T14:59:59Z"), "2026-12-23", 422},
		{"日本時間の日付が変わった直後", utc("2026-12-22T15:00:00Z"), "2026-12-23", 200},
		{"日本時間の昼", utc("2026-12-23T03:00:00Z"), "2026-12-24", 422},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.handler.now = func() time.Time { return tt.now }

			w := e.patch(`{"name":"a","name_kana":"ア","gender":"male","birthday":"` + tt.birthday + `"}`)

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d（%s）", w.Code, tt.want, w.Body.String())
			}
			if tt.want == 422 {
				if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{"生年月日は未来日付にできません。"}) {
					t.Errorf("errors = %v", got)
				}
			}
		})
	}
}

func TestProfileHandler_UpdateProfile_AddressIDOutOfRange(t *testing.T) {
	for _, id := range []string{"0", "-1", "9223372036854775808", "99999999999999999999", `"abc"`} {
		t.Run(id, func(t *testing.T) {
			e := newEnv(t)

			w := e.patch(`{"name":"a","name_kana":"ア","gender":"male","address_id":` + id + `}`)

			want := []string{"住所が不正です。"}
			if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
				t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
			}
			if len(e.addresses.exists) != 0 {
				t.Errorf("master-dataを呼びました: %v", e.addresses.exists)
			}
		})
	}

	t.Run("int64の最大値はmaster-dataで確かめる", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":"a","name_kana":"ア","gender":"male","address_id":9223372036854775807}`)

		if w.Code != http.StatusUnprocessableEntity ||
			!reflect.DeepEqual(e.addresses.exists, []uint{9223372036854775807}) {
			t.Errorf("status = %d, 呼び出し = %v", w.Code, e.addresses.exists)
		}
	})
}

func TestProfileHandler_UpdateProfile_AddressNotFound(t *testing.T) {
	t.Run("存在しない住所は422", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":"a","name_kana":"ア","gender":"male","address_id":424242}`)

		want := []string{"住所が不正です。"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, errorMessages(t, w), want)
		}
		if !reflect.DeepEqual(e.addresses.exists, []uint{424242}) {
			t.Errorf("ExistsAddress の引数 = %v, want [424242]", e.addresses.exists)
		}
	})

	t.Run("住所の確認の失敗は500", func(t *testing.T) {
		e := newEnv(t)
		e.addresses.err = http.ErrAbortHandler

		w := e.patch(`{"name":"a","name_kana":"ア","gender":"male","address_id":1}`)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", w.Code)
		}
	})
}

func TestProfileHandler_UpdateProfile_CreatesPersonalInfo(t *testing.T) {
	e := newEnv(t)
	addressID := e.addAddress(t)

	w := e.patch(validBody(addressID))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	rows := e.infoRows(t, e.userID)
	if len(rows) != 1 {
		t.Fatalf("個人情報の行数 = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.PhoneNumber == nil || *row.PhoneNumber != "09012345678" ||
		row.Birthday == nil || row.Birthday.Format(time.DateOnly) != "2000-01-02" ||
		row.Gender == nil || *row.Gender != 1 {
		t.Errorf("個人情報 = %+v", row)
	}

	user := e.userRow(t, e.userID)
	if user.Name != "新しい氏名" || user.NameKana != "アタラシイシメイ" ||
		user.AddressID == nil || *user.AddressID != addressID {
		t.Errorf("users = %+v", user)
	}

	info, _ := decode(t, w)["user"].(map[string]any)["user_personal_info"].(map[string]any)
	if info["id"] != float64(row.ID) {
		t.Errorf("応答の user_personal_info.id = %v, want %d", info["id"], row.ID)
	}
}

func TestProfileHandler_UpdateProfile_UpdatesExistingPersonalInfo(t *testing.T) {
	e := newEnv(t)
	id := testdb.Insert(t, e.tx, testdb.UserPersonalInfos, map[string]any{
		"user_id": e.userID, "phone_number": "0311111111", "birthday": "1999-09-09", "gender": 0,
	})

	w := e.patch(validBody(0))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	rows := e.infoRows(t, e.userID)
	if len(rows) != 1 || rows[0].ID != id {
		t.Fatalf("個人情報の行 = %+v, want id = %d の1行のまま", rows, id)
	}
	if rows[0].PhoneNumber == nil || *rows[0].PhoneNumber != "09012345678" ||
		rows[0].Gender == nil || *rows[0].Gender != 1 {
		t.Errorf("個人情報 = %+v, want 更新される", rows[0])
	}
}

func TestProfileHandler_UpdateProfile_PhoneNumberNullAndEmpty(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantNil bool
		want    string
	}{
		{name: "キーなしはNULL", body: `{"name":"a","name_kana":"ア","gender":"male"}`, wantNil: true},
		{name: "nullはNULL", wantNil: true,
			body: `{"name":"a","name_kana":"ア","gender":"male","phone_number":null}`},
		{name: "空文字は空文字", body: `{"name":"a","name_kana":"ア","gender":"male","phone_number":""}`},
		{name: "空白だけはそのまま保存", want: "  ",
			body: `{"name":"a","name_kana":"ア","gender":"male","phone_number":"  "}`},
		{name: "全角空白だけはそのまま保存", want: "　",
			body: `{"name":"a","name_kana":"ア","gender":"male","phone_number":"　"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)

			w := e.patch(tt.body)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
			}
			stored := e.infoRows(t, e.userID)[0].PhoneNumber
			info, _ := decode(t, w)["user"].(map[string]any)["user_personal_info"].(map[string]any)
			responded, ok := info["phone_number"]
			if !ok {
				t.Fatal("応答の user_personal_info に phone_number がありません")
			}

			if tt.wantNil && (stored != nil || responded != nil) {
				t.Errorf("保存 = %v, 応答 = %v, want ともにnull", stored, responded)
			}
			if !tt.wantNil && (stored == nil || *stored != tt.want || responded != tt.want) {
				t.Errorf("保存 = %v, 応答 = %v, want ともに %q", stored, responded, tt.want)
			}
		})
	}
}

func TestProfileHandler_UpdateProfile_OnlyOwnRecord(t *testing.T) {
	e := newEnv(t)
	other := insertUser(t, e.tx, map[string]any{"name": "他人", "name_kana": "タニン"})
	otherInfo := testdb.Insert(t, e.tx, testdb.UserPersonalInfos, map[string]any{
		"user_id": other, "phone_number": "0399999999", "gender": 2,
	})

	// 本文で他人のidを指定しても、ログイン中のユーザーだけが更新される
	body := strings.TrimSuffix(validBody(0), "}") +
		`,"id":` + itoa(other) + `,"user_id":` + itoa(other) + `}`
	w := e.patch(body)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	if got := e.userRow(t, other); got.Name != "他人" || got.NameKana != "タニン" {
		t.Errorf("他人のusers = %+v, want 変更されない", got)
	}
	rows := e.infoRows(t, other)
	if len(rows) != 1 || rows[0].ID != otherInfo || rows[0].PhoneNumber == nil ||
		*rows[0].PhoneNumber != "0399999999" || rows[0].Gender == nil || *rows[0].Gender != 2 {
		t.Errorf("他人の個人情報 = %+v, want 変更されない", rows)
	}
	if got := e.userRow(t, e.userID).Name; got != "新しい氏名" {
		t.Errorf("自分の name = %q, want 更新される", got)
	}
}

func TestProfileHandler_UpdateProfile_InvalidBody(t *testing.T) {
	t.Run("JSONとして不正な本文は422", func(t *testing.T) {
		e := newEnv(t)

		w := e.patch(`{"name":`)

		if w.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", w.Code)
		}
		if e.users.calls != 0 {
			t.Errorf("FindCurrentUser の呼び出し = %d回, want 0回", e.users.calls)
		}
	})

	t.Run("空の本文・オブジェクトでない本文は、全項目が未指定として検証される", func(t *testing.T) {
		for _, body := range []string{"", `[]`, `"x"`, `{}`} {
			e := newEnv(t)

			w := e.patch(body)

			want := []string{
				"氏名を入力してください", "氏名カナを入力してください", "氏名カナはカタカナで入力してください", "性別は一覧にありません",
			}
			if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
				t.Errorf("本文 %q: status = %d, errors = %v, want 422, %v",
					body, w.Code, errorMessages(t, w), want)
			}
		}
	})
}

// looseCase は、型が合わない入力と、Railsと同じ変換をした結果の期待値です。
type looseCase struct {
	name string
	body string
	// 422のとき、errors に並ぶメッセージ。空なら200を期待する
	messages []string
	// master-data へ渡される住所ID
	exists []uint
	// 200のとき、保存された値
	storedName string
	birthday   string // 空ならNULL
}

const baseBody = `"name":"a","name_kana":"ア","gender":"male"`

func looseCases() []looseCase {
	const addrInvalid = "住所が不正です。"

	return []looseCase{
		{name: "address_idが文字列abcは0で不正", body: `{` + baseBody + `,"address_id":"abc"}`,
			messages: []string{addrInvalid}},
		{name: "address_idが文字列1.5は1", body: `{` + baseBody + `,"address_id":"1.5"}`,
			messages: []string{addrInvalid}, exists: []uint{1}},
		{name: "address_idが小数3.9は3", body: `{` + baseBody + `,"address_id":3.9}`,
			messages: []string{addrInvalid}, exists: []uint{3}},
		{name: "address_idが12abcは12", body: `{` + baseBody + `,"address_id":"12abc"}`,
			messages: []string{addrInvalid}, exists: []uint{12}},
		{name: "address_idが空文字は未指定", body: `{` + baseBody + `,"address_id":""}`,
			storedName: "a"},
		{name: "address_idが巨大な整数は不正", body: `{` + baseBody + `,"address_id":1e20}`,
			messages: []string{addrInvalid}},
		{name: "address_idが真偽値は未指定", body: `{` + baseBody + `,"address_id":true}`,
			storedName: "a"},
		{name: "birthdayが解釈できない文字列は未指定", body: `{` + baseBody + `,"birthday":"abc"}`,
			storedName: "a"},
		{name: "birthdayが存在しない日付は未指定", body: `{` + baseBody + `,"birthday":"2020-02-31"}`,
			storedName: "a"},
		{name: "birthdayが数値は未指定", body: `{` + baseBody + `,"birthday":20200105}`,
			storedName: "a"},
		{name: "birthdayが正しい日付", body: `{` + baseBody + `,"birthday":"2020-02-29"}`,
			storedName: "a", birthday: "2020-02-29"},
		{name: "nameが数値は10進表記の文字列", body: `{"name":123,"name_kana":"ア","gender":"male"}`,
			storedName: "123"},
		{name: "name_kanaが数値はカタカナでない", body: `{"name":"a","name_kana":123,"gender":"male"}`,
			messages: []string{"氏名カナはカタカナで入力してください"}},
		{name: "genderが真偽値は未指定", body: `{"name":"a","name_kana":"ア","gender":true}`,
			messages: []string{"性別は一覧にありません"}},
		{name: "phone_numberが10桁の数値", body: `{` + baseBody + `,"phone_number":9012345678}`,
			storedName: "a"},
		{name: "phone_numberが指数表記の数値は桁が不正", body: `{` + baseBody + `,"phone_number":1e10}`,
			messages: []string{"電話番号が不正です"}},
		{name: "phone_numberがオブジェクトは未指定", body: `{` + baseBody + `,"phone_number":{"a":1}}`,
			storedName: "a"},
	}
}

func TestProfileHandler_UpdateProfile_LooseTypes(t *testing.T) {
	for _, tt := range looseCases() {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)

			w := e.patch(tt.body)

			if tt.messages != nil {
				got := errorMessages(t, w)
				if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(got, tt.messages) {
					t.Errorf("status = %d, errors = %v, want 422, %v", w.Code, got, tt.messages)
				}
			} else if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
			}

			if !reflect.DeepEqual(e.addresses.exists, tt.exists) {
				t.Errorf("master-dataへ渡した住所ID = %v, want %v", e.addresses.exists, tt.exists)
			}
			if tt.messages == nil {
				assertStored(t, e, tt)
			}
		})
	}
}

func assertStored(t *testing.T, e *env, tt looseCase) {
	t.Helper()

	if got := e.userRow(t, e.userID).Name; got != tt.storedName {
		t.Errorf("name = %q, want %q", got, tt.storedName)
	}

	row := e.infoRows(t, e.userID)[0]
	if (row.Birthday == nil) != (tt.birthday == "") ||
		(row.Birthday != nil && row.Birthday.Format(time.DateOnly) != tt.birthday) {
		t.Errorf("birthday = %v, want %q", row.Birthday, tt.birthday)
	}
}
