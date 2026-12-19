package response_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
)

// toMap は、v をJSONにしてから map に戻します。出力されたJSONのキーと値をそのまま検証するためです。
func toMap(t *testing.T, v any) map[string]any {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var m map[string]any
	if err = json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	return m
}

// child は、m[key] を map として返します。map でなければテストを止めます。
func child(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()

	v, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("%s = %v, want オブジェクト", key, m[key])
	}

	return v
}

func ptr[T any](v T) *T { return &v }

func fullDetail() dto.UserDetail {
	return dto.UserDetail{
		AccountID: 1, Email: "taro@example.com", RoleID: 2, RoleName: "teacher",
		AccountLinked: ptr(true),
		HighSchool:    &application.HighSchoolSummary{ID: 3, Name: "高校", CSVManaged: true},
		Grade:         &application.GradeSummary{ID: 4, Year: 1, DisplayName: "1年"},
		Profile: application.ProfileSummary{
			Name: "太郎", NameKana: "タロウ", ProfileCompleted: true,
			PersonalInfoID: ptr(uint(5)), PhoneNumber: ptr("09012345678"), Gender: ptr("male"),
			Birthday: ptr(time.Date(2008, 4, 2, 0, 0, 0, 0, time.UTC)),
			Address: &application.AddressView{
				ID: 6, PostalCode: "1000001", City: "千代田区", Town: ptr("1-2-3"),
				PrefectureID: ptr(uint(13)), PrefectureName: ptr("東京都"),
			},
		},
		TeacherPermission: &application.TeacherPermissionSummary{
			ID: 7, GradeScope: "all_grades", ManageOtherTeachers: true,
		},
	}
}

func TestNewUserResponse(t *testing.T) {
	t.Run("すべてのJSONキーが出力される", testUserResponseAllKeys)
	t.Run("未設定の項目がnullになる", testUserResponseNullForUnset)
	t.Run("birthdayが2006-01-02形式になる", testUserResponseBirthdayFormat)
	t.Run("都道府県が未設定の住所はprefectureがnull", testUserResponseNullPrefecture)
}

// すべてのJSONキーが出力される
func testUserResponseAllKeys(t *testing.T) {
	got := toMap(t, response.NewUserResponse(fullDetail()))

	want := map[string]any{
		"id": float64(1), "name": "太郎", "name_kana": "タロウ", "email": "taro@example.com",
		"profile_completed": true, "account_linked": true,
		"user_personal_info": map[string]any{
			"id": float64(5), "phone_number": "09012345678", "birthday": "2008-04-02", "gender": "male",
		},
		"teacher_permission": map[string]any{
			"id": float64(7), "grade_scope": "all_grades", "manage_other_teachers": true,
		},
		"user_role":   map[string]any{"id": float64(2), "name": "teacher"},
		"high_school": map[string]any{"id": float64(3), "name": "高校", "csv_managed": true},
		"address": map[string]any{
			"id": float64(6), "postal_code": "1000001", "city": "千代田区", "town": "1-2-3",
			"prefecture": map[string]any{"id": float64(13), "name": "東京都"},
		},
		"grade": map[string]any{"id": float64(4), "year": float64(1), "display_name": "1年"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewUserResponse() のJSON = %v, want %v", got, want)
	}
}

// 未設定の項目がnullになる
func testUserResponseNullForUnset(t *testing.T) {
	got := toMap(t, response.NewUserResponse(dto.UserDetail{
		AccountID: 9, Email: "s@example.com", RoleID: 1, RoleName: "student",
	}))

	for _, key := range []string{
		"account_linked", "user_personal_info", "teacher_permission", "high_school", "address", "grade",
	} {
		if v, ok := got[key]; !ok || v != nil {
			t.Errorf("%s = %v（キーあり %v）, want nullで出力", key, v, ok)
		}
	}
}

// birthdayが2006-01-02形式になる
func testUserResponseBirthdayFormat(t *testing.T) {
	d := fullDetail()
	d.Profile.Birthday = ptr(time.Date(2008, 4, 2, 0, 0, 0, 0, time.UTC))

	info := child(t, toMap(t, response.NewUserResponse(d)), "user_personal_info")
	if info["birthday"] != "2008-04-02" {
		t.Errorf("birthday = %v, want 2008-04-02", info["birthday"])
	}

	d.Profile.Birthday = nil
	info = child(t, toMap(t, response.NewUserResponse(d)), "user_personal_info")
	if v, ok := info["birthday"]; !ok || v != nil {
		t.Errorf("birthday = %v（キーあり %v）, want null", v, ok)
	}
}

// 都道府県が未設定の住所はprefectureがnull
func testUserResponseNullPrefecture(t *testing.T) {
	d := fullDetail()
	d.Profile.Address.PrefectureID, d.Profile.Address.PrefectureName = nil, nil

	address := child(t, toMap(t, response.NewUserResponse(d)), "address")
	if v, ok := address["prefecture"]; !ok || v != nil {
		t.Errorf("prefecture = %v（キーあり %v）, want null", v, ok)
	}
	if address["city"] != "千代田区" {
		t.Errorf("city = %v, want 千代田区", address["city"])
	}
}

func TestNewUserEnvelope(t *testing.T) {
	t.Run("userキーで包み登録のUserResponseは包まない", func(t *testing.T) {
		d := fullDetail()

		envelope := toMap(t, response.NewUserEnvelope(d))
		if len(envelope) != 1 {
			t.Errorf("NewUserEnvelope() のキー = %v, want userだけ", envelope)
		}
		if !reflect.DeepEqual(child(t, envelope, "user"), toMap(t, response.NewUserResponse(d))) {
			t.Errorf("user = %v, want NewUserResponse と同じ内容", envelope["user"])
		}

		if _, wrapped := toMap(t, response.NewUserResponse(d))["user"]; wrapped {
			t.Error("NewUserResponse() が userキーで包まれています")
		}
	})
}

func TestMessageResponse(t *testing.T) {
	t.Run("messageキーのJSONになる", func(t *testing.T) {
		got := toMap(t, response.MessageResponse{Message: "ログアウトしました"})

		want := map[string]any{"message": "ログアウトしました"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("JSON = %v, want %v", got, want)
		}
	})
}
