package response_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/response"
)

func ptr[T any](v T) *T { return &v }

func toMap(t *testing.T, v any) map[string]any {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	return m
}

func fullView() application.CurrentUserView {
	birthday := time.Date(2005, 4, 3, 0, 0, 0, 0, time.UTC)

	return application.CurrentUserView{
		ID: 7, Name: "山田 太郎", NameKana: "ヤマダ タロウ", Email: "a@example.com",
		ProfileCompleted: true,
		AccountLinked:    ptr(true),
		UserPersonalInfo: &application.PersonalInfoView{
			ID: 11, PhoneNumber: ptr("09012345678"), Birthday: &birthday, Gender: ptr("female"),
		},
		TeacherPermission: &application.TeacherPermissionView{
			ID: 5, GradeScope: "all_grades", ManageOtherTeachers: true,
		},
		UserRole:   application.UserRoleView{ID: 2, Name: "teacher"},
		HighSchool: &application.HighSchoolView{ID: 3, Name: "高校", CSVManaged: true},
		Address: &application.AddressView{
			ID: 9, PostalCode: "060-0001", City: "札幌市", Town: ptr("町"),
			PrefectureID: ptr(uint(1)), PrefectureName: ptr("北海道"),
		},
		Grade: &application.GradeView{ID: 4, Year: 2, DisplayName: "2年"},
	}
}

func TestNewUserEnvelope_WrapsUser(t *testing.T) {
	got := toMap(t, response.NewUserEnvelope(fullView()))

	if len(got) != 1 {
		t.Fatalf("最上位のキー = %v, want userのみ", got)
	}
	user, ok := got["user"].(map[string]any)
	if !ok {
		t.Fatalf("user = %v, want オブジェクト", got["user"])
	}
	if user["id"] != float64(7) || user["email"] != "a@example.com" {
		t.Errorf("user = %v", user)
	}
}

func TestNewUserEnvelope_AllFields(t *testing.T) {
	got := toMap(t, response.NewUserEnvelope(fullView()))["user"]

	want := map[string]any{
		"id": float64(7), "name": "山田 太郎", "name_kana": "ヤマダ タロウ",
		"email": "a@example.com", "profile_completed": true, "account_linked": true,
		"user_personal_info": map[string]any{
			"id": float64(11), "phone_number": "09012345678", "birthday": "2005-04-03",
			"gender": "female",
		},
		"teacher_permission": map[string]any{
			"id": float64(5), "grade_scope": "all_grades", "manage_other_teachers": true,
		},
		"user_role":   map[string]any{"id": float64(2), "name": "teacher"},
		"high_school": map[string]any{"id": float64(3), "name": "高校", "csv_managed": true},
		"address": map[string]any{
			"id": float64(9), "postal_code": "060-0001", "city": "札幌市", "town": "町",
			"prefecture": map[string]any{"id": float64(1), "name": "北海道"},
		},
		"grade": map[string]any{"id": float64(4), "year": float64(2), "display_name": "2年"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("user = %v\nwant %v", got, want)
	}
}

func TestNewUserEnvelope_NullFields(t *testing.T) {
	view := application.CurrentUserView{
		ID: 1, Email: "a@example.com", UserRole: application.UserRoleView{ID: 1, Name: "admin"},
		Address: &application.AddressView{ID: 9, PostalCode: "060-0001", City: "市"},
	}

	got := toMap(t, response.NewUserEnvelope(view))["user"].(map[string]any)

	for _, key := range []string{
		"account_linked", "user_personal_info", "teacher_permission", "high_school", "grade",
	} {
		if v, ok := got[key]; !ok || v != nil {
			t.Errorf("%s = %v (キーあり=%v), want null", key, v, ok)
		}
	}

	address := got["address"].(map[string]any)
	if v, ok := address["prefecture"]; !ok || v != nil {
		t.Errorf("address.prefecture = %v, want null", v)
	}
	if v, ok := address["town"]; !ok || v != nil {
		t.Errorf("address.town = %v, want null", v)
	}
	if got["profile_completed"] != false {
		t.Errorf("profile_completed = %v, want false", got["profile_completed"])
	}
}

func TestNewUserEnvelope_NullPersonalInfoFields(t *testing.T) {
	view := fullView()
	view.UserPersonalInfo = &application.PersonalInfoView{ID: 11, PhoneNumber: ptr("")}

	info := toMap(t, response.NewUserEnvelope(view))["user"].(map[string]any)["user_personal_info"]

	want := map[string]any{"id": float64(11), "phone_number": "", "birthday": nil, "gender": nil}
	if !reflect.DeepEqual(info, want) {
		t.Errorf("user_personal_info = %v, want %v", info, want)
	}
}
