// Package response は、profile Context のレスポンス本文の型を定義します。
package response

import "github.com/yuta20253/edu-platform/go/internal/profile/application"

// birthdayLayout は、Railsの date 型の出力と同じ形式です。
const birthdayLayout = "2006-01-02"

// UserEnvelope は、PATCH /api/v1/profile の最上位の形（{"user": {...}}）です。
type UserEnvelope struct {
	User ProfileResponse `json:"user"`
}

// ProfileResponse は、ログイン・GET /api/v1/me と同じ形のユーザー情報一式です。
// 未設定の項目は null で出力します。
type ProfileResponse struct {
	ID                uint                       `json:"id"`
	Name              string                     `json:"name"`
	NameKana          string                     `json:"name_kana"`
	Email             string                     `json:"email"`
	ProfileCompleted  bool                       `json:"profile_completed"`
	AccountLinked     *bool                      `json:"account_linked"`
	UserPersonalInfo  *PersonalInfoResponse      `json:"user_personal_info"`
	TeacherPermission *TeacherPermissionResponse `json:"teacher_permission"`
	UserRole          UserRoleResponse           `json:"user_role"`
	HighSchool        *HighSchoolResponse        `json:"high_school"`
	Address           *AddressResponse           `json:"address"`
	Grade             *GradeResponse             `json:"grade"`
}

// PersonalInfoResponse は個人情報です。未登録の場合、ProfileResponse 側が null になります。
type PersonalInfoResponse struct {
	ID          uint    `json:"id"`
	PhoneNumber *string `json:"phone_number"`
	Birthday    *string `json:"birthday"`
	Gender      *string `json:"gender"`
}

// TeacherPermissionResponse は教員の権限設定です。
type TeacherPermissionResponse struct {
	ID                  uint   `json:"id"`
	GradeScope          string `json:"grade_scope"`
	ManageOtherTeachers bool   `json:"manage_other_teachers"`
}

// UserRoleResponse はロールです。
type UserRoleResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// HighSchoolResponse は所属高校です。
type HighSchoolResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	CSVManaged bool   `json:"csv_managed"`
}

// PrefectureResponse は都道府県です。
type PrefectureResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// AddressResponse は住所です。都道府県が未設定の住所では prefecture が null になります。
type AddressResponse struct {
	ID         uint                `json:"id"`
	PostalCode string              `json:"postal_code"`
	City       string              `json:"city"`
	Town       *string             `json:"town"`
	Prefecture *PrefectureResponse `json:"prefecture"`
}

// GradeResponse は学年です。
type GradeResponse struct {
	ID          uint   `json:"id"`
	Year        int    `json:"year"`
	DisplayName string `json:"display_name"`
}

// NewUserEnvelope は、application.CurrentUserView から {"user": {...}} の形のレスポンスを組み立てます。
func NewUserEnvelope(v application.CurrentUserView) UserEnvelope {
	r := ProfileResponse{
		ID:               v.ID,
		Name:             v.Name,
		NameKana:         v.NameKana,
		Email:            v.Email,
		ProfileCompleted: v.ProfileCompleted,
		AccountLinked:    v.AccountLinked,
		UserPersonalInfo: newPersonalInfo(v.UserPersonalInfo),
		UserRole:         UserRoleResponse{ID: v.UserRole.ID, Name: v.UserRole.Name},
		Address:          newAddress(v.Address),
	}

	if p := v.TeacherPermission; p != nil {
		r.TeacherPermission = &TeacherPermissionResponse{
			ID: p.ID, GradeScope: p.GradeScope, ManageOtherTeachers: p.ManageOtherTeachers,
		}
	}

	if h := v.HighSchool; h != nil {
		r.HighSchool = &HighSchoolResponse{ID: h.ID, Name: h.Name, CSVManaged: h.CSVManaged}
	}

	if g := v.Grade; g != nil {
		r.Grade = &GradeResponse{ID: g.ID, Year: g.Year, DisplayName: g.DisplayName}
	}

	return UserEnvelope{User: r}
}

func newPersonalInfo(p *application.PersonalInfoView) *PersonalInfoResponse {
	if p == nil {
		return nil
	}

	info := &PersonalInfoResponse{ID: p.ID, PhoneNumber: p.PhoneNumber, Gender: p.Gender}

	if p.Birthday != nil {
		birthday := p.Birthday.Format(birthdayLayout)
		info.Birthday = &birthday
	}

	return info
}

func newAddress(a *application.AddressView) *AddressResponse {
	if a == nil {
		return nil
	}

	r := &AddressResponse{ID: a.ID, PostalCode: a.PostalCode, City: a.City, Town: a.Town}

	if a.PrefectureID != nil && a.PrefectureName != nil {
		r.Prefecture = &PrefectureResponse{ID: *a.PrefectureID, Name: *a.PrefectureName}
	}

	return r
}
