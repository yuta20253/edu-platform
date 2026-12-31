package main

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/profile"
)

// userDetailGetter は、アダプタが使う authentication の操作です。
// 本番では *authentication.Context を渡します。
type userDetailGetter interface {
	GetCurrentUser(ctx context.Context, accountID uint) (authentication.UserDetail, error)
}

// currentUserReader は、profile へ渡す CurrentUserReader です。
// authentication は profile を使って組み立てるため、getter は組み立ての後から差し込みます。
type currentUserReader struct {
	getter userDetailGetter
}

var _ profile.CurrentUserReader = (*currentUserReader)(nil)

// FindCurrentUser は、指定したユーザーの最新のユーザー情報一式を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - profile.CurrentUserView: ユーザー情報一式
//   - error: 失敗の内容
func (r *currentUserReader) FindCurrentUser(
	ctx context.Context,
	userID uint,
) (profile.CurrentUserView, error) {
	detail, err := r.getter.GetCurrentUser(ctx, userID)
	if err != nil {
		return profile.CurrentUserView{}, fmt.Errorf("ユーザー情報の取得に失敗しました: %w", err)
	}

	return toCurrentUserView(detail), nil
}

// toCurrentUserView は、UserDetail を profile の CurrentUserView へ詰め替えます。
//
// 引数:
//   - d: authentication のユーザー情報
//
// 戻り値:
//   - profile.CurrentUserView: profile のユーザー情報
func toCurrentUserView(d authentication.UserDetail) profile.CurrentUserView {
	view := profile.CurrentUserView{
		ID:               d.AccountID,
		Name:             d.Profile.Name,
		NameKana:         d.Profile.NameKana,
		Email:            d.Email,
		ProfileCompleted: d.Profile.ProfileCompleted,
		AccountLinked:    d.AccountLinked,
		UserPersonalInfo: toPersonalInfoView(d.Profile),
		UserRole:         profile.UserRoleView{ID: d.RoleID, Name: d.RoleName},
		Address:          toAddressView(d.Profile.Address),
	}

	if p := d.TeacherPermission; p != nil {
		view.TeacherPermission = &profile.TeacherPermissionView{
			ID: p.ID, GradeScope: p.GradeScope, ManageOtherTeachers: p.ManageOtherTeachers,
		}
	}

	if h := d.HighSchool; h != nil {
		view.HighSchool = &profile.HighSchoolView{ID: h.ID, Name: h.Name, CSVManaged: h.CSVManaged}
	}

	if g := d.Grade; g != nil {
		view.Grade = &profile.GradeView{ID: g.ID, Year: g.Year, DisplayName: g.DisplayName}
	}

	return view
}

// toPersonalInfoView は、プロフィールの概要から個人情報を取り出します。
//
// 引数:
//   - p: プロフィールの概要
//
// 戻り値:
//   - *profile.PersonalInfoView: 個人情報。未登録なら nil
func toPersonalInfoView(p authentication.ProfileSummary) *profile.PersonalInfoView {
	if p.PersonalInfoID == nil {
		return nil
	}

	return &profile.PersonalInfoView{
		ID: *p.PersonalInfoID, PhoneNumber: p.PhoneNumber, Birthday: p.Birthday, Gender: p.Gender,
	}
}

func toAddressView(a *authentication.AddressView) *profile.AddressView {
	if a == nil {
		return nil
	}

	return &profile.AddressView{
		ID: a.ID, PostalCode: a.PostalCode, City: a.City, Town: a.Town,
		PrefectureID: a.PrefectureID, PrefectureName: a.PrefectureName,
	}
}
