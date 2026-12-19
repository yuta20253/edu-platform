// Package response は authentication Context のレスポンス本文の型を定義します。
package response

import (
	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
)

// birthdayLayout は、Railsの date 型の出力と同じ形式です。
const birthdayLayout = "2006-01-02"

// UserResponse は、ログイン・登録・GET /api/v1/me に共通するユーザー情報一式です。
// 未設定の項目は null で出力します。
type UserResponse struct {
	ID                uint                       `json:"id"`
	Name              string                     `json:"name"`
	NameKana          string                     `json:"name_kana"`
	Email             string                     `json:"email"`
	ProfileCompleted  bool                       `json:"profile_completed"`
	AccountLinked     *bool                      `json:"account_linked"`
	UserPersonalInfo  *UserPersonalInfoResponse  `json:"user_personal_info"`
	TeacherPermission *TeacherPermissionResponse `json:"teacher_permission"`
	UserRole          UserRoleResponse           `json:"user_role"`
	HighSchool        *HighSchoolResponse        `json:"high_school"`
	Address           *AddressResponse           `json:"address"`
	Grade             *GradeResponse             `json:"grade"`
}

// UserEnvelope は、ログイン・GET /api/v1/me の最上位の形（{"user": {...}}）です。
// 登録は UserResponse を包まずに返します。
type UserEnvelope struct {
	User UserResponse `json:"user"`
}

// UserPersonalInfoResponse は個人情報です。未登録の場合、UserResponse 側が null になります。
type UserPersonalInfoResponse struct {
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

// NewUserResponse は、dto.UserDetail から UserResponse を組み立てます。
func NewUserResponse(d dto.UserDetail) UserResponse {
	r := UserResponse{
		ID:               d.AccountID,
		Name:             d.Profile.Name,
		NameKana:         d.Profile.NameKana,
		Email:            d.Email,
		ProfileCompleted: d.Profile.ProfileCompleted,
		AccountLinked:    d.AccountLinked,
		UserPersonalInfo: newPersonalInfo(d.Profile),
		UserRole:         UserRoleResponse{ID: d.RoleID, Name: d.RoleName},
		Address:          newAddress(d.Profile.Address),
	}

	if p := d.TeacherPermission; p != nil {
		r.TeacherPermission = &TeacherPermissionResponse{
			ID: p.ID, GradeScope: p.GradeScope, ManageOtherTeachers: p.ManageOtherTeachers,
		}
	}

	if h := d.HighSchool; h != nil {
		r.HighSchool = &HighSchoolResponse{ID: h.ID, Name: h.Name, CSVManaged: h.CSVManaged}
	}

	if g := d.Grade; g != nil {
		r.Grade = &GradeResponse{ID: g.ID, Year: g.Year, DisplayName: g.DisplayName}
	}

	return r
}

// NewUserEnvelope は、dto.UserDetail から {"user": {...}} の形のレスポンスを組み立てます。
func NewUserEnvelope(d dto.UserDetail) UserEnvelope {
	return UserEnvelope{User: NewUserResponse(d)}
}

func newPersonalInfo(p application.ProfileSummary) *UserPersonalInfoResponse {
	if p.PersonalInfoID == nil {
		return nil
	}

	info := &UserPersonalInfoResponse{
		ID: *p.PersonalInfoID, PhoneNumber: p.PhoneNumber, Gender: p.Gender,
	}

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
