package response_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
)

func toMap(t *testing.T, v any) map[string]any {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal error = %v", err)
	}

	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Unmarshal error = %v", err)
	}

	return m
}

func fullDetail() dto.UserDetail {
	birthday := time.Date(2008, 4, 2, 0, 0, 0, 0, time.UTC)
	phone, gender, town := "09012345678", "male", "1-2-3"
	personalID, prefID := uint(5), uint(13)
	prefName := "東京都"
	linked := true

	return dto.UserDetail{
		AccountID: 1, Email: "taro@example.com", RoleID: 2, RoleName: "teacher",
		AccountLinked: &linked,
		HighSchool:    &authentication.HighSchoolSummary{ID: 3, Name: "高校", CSVManaged: true},
		Grade:         &authentication.GradeSummary{ID: 4, Year: 1, DisplayName: "1年"},
		Profile: authentication.ProfileSummary{
			Name: "太郎", NameKana: "タロウ", ProfileCompleted: true,
			PersonalInfoID: &personalID, PhoneNumber: &phone, Birthday: &birthday, Gender: &gender,
			Address: &authentication.AddressView{
				ID: 6, PostalCode: "1000001", City: "千代田区", Town: &town,
				PrefectureID: &prefID, PrefectureName: &prefName,
			},
		},
		TeacherPermission: &authentication.TeacherPermissionSummary{
			ID: 7, GradeScope: "all_grades", ManageOtherTeachers: true,
		},
	}
}

func TestNewUserResponse_Full(t *testing.T) {
	got := toMap(t, response.NewUserResponse(fullDetail()))

	checks := map[string]any{
		"id": float64(1), "name": "太郎", "name_kana": "タロウ", "email": "taro@example.com",
		"profile_completed": true, "account_linked": true,
	}
	for k, want := range checks {
		if got[k] != want {
			t.Errorf("%s = %v, want %v", k, got[k], want)
		}
	}

	info := got["user_personal_info"].(map[string]any)
	if info["id"] != float64(5) || info["birthday"] != "2008-04-02" ||
		info["phone_number"] != "09012345678" || info["gender"] != "male" {
		t.Errorf("user_personal_info = %v", info)
	}

	assertNested(t, got)
}

func assertNested(t *testing.T, got map[string]any) {
	t.Helper()

	role := got["user_role"].(map[string]any)
	if role["id"] != float64(2) || role["name"] != "teacher" {
		t.Errorf("user_role = %v", role)
	}

	perm := got["teacher_permission"].(map[string]any)
	if perm["id"] != float64(7) || perm["grade_scope"] != "all_grades" ||
		perm["manage_other_teachers"] != true {
		t.Errorf("teacher_permission = %v", perm)
	}

	hs := got["high_school"].(map[string]any)
	if hs["id"] != float64(3) || hs["name"] != "高校" || hs["csv_managed"] != true {
		t.Errorf("high_school = %v", hs)
	}

	grade := got["grade"].(map[string]any)
	if grade["id"] != float64(4) || grade["year"] != float64(1) || grade["display_name"] != "1年" {
		t.Errorf("grade = %v", grade)
	}

	addr := got["address"].(map[string]any)
	pref := addr["prefecture"].(map[string]any)

	if addr["id"] != float64(6) || addr["postal_code"] != "1000001" || addr["city"] != "千代田区" ||
		addr["town"] != "1-2-3" || pref["id"] != float64(13) || pref["name"] != "東京都" {
		t.Errorf("address = %v", addr)
	}
}

func TestNewUserResponse_Minimal(t *testing.T) {
	got := toMap(t, response.NewUserResponse(dto.UserDetail{
		AccountID: 9, Email: "s@example.com", RoleID: 1, RoleName: "student",
	}))

	for _, k := range []string{
		"account_linked", "user_personal_info", "teacher_permission",
		"high_school", "address", "grade",
	} {
		v, ok := got[k]
		if !ok || v != nil {
			t.Errorf("%s = %v (存在=%v), want null", k, v, ok)
		}
	}
}

func TestNewUserResponse_AddressWithoutPrefecture(t *testing.T) {
	d := dto.UserDetail{Profile: authentication.ProfileSummary{
		Address: &authentication.AddressView{ID: 1, PostalCode: "1", City: "c"},
	}}
	addr := toMap(t, response.NewUserResponse(d))["address"].(map[string]any)

	if v, ok := addr["prefecture"]; !ok || v != nil {
		t.Errorf("prefecture = %v (存在=%v), want null", v, ok)
	}

	if v, ok := addr["town"]; !ok || v != nil {
		t.Errorf("town = %v (存在=%v), want null", v, ok)
	}
}

func TestNewUserEnvelope(t *testing.T) {
	got := toMap(t, response.NewUserEnvelope(fullDetail()))

	user, ok := got["user"].(map[string]any)
	if !ok || user["email"] != "taro@example.com" {
		t.Errorf("envelope = %v, want {user: {...}}", got)
	}
}
