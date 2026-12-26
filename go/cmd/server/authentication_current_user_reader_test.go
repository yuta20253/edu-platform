package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/profile"
)

// fakeUserDetailGetter は、呼び出されたアカウントIDを記録し、用意した結果を返します。
type fakeUserDetailGetter struct {
	detail     authentication.UserDetail
	err        error
	accountIDs []uint
}

func (f *fakeUserDetailGetter) GetCurrentUser(
	_ context.Context, accountID uint,
) (authentication.UserDetail, error) {
	f.accountIDs = append(f.accountIDs, accountID)

	return f.detail, f.err
}

// fullUserDetail は、すべての項目が埋まった UserDetail と、対応する CurrentUserView を返します。
func fullUserDetail() (authentication.UserDetail, profile.CurrentUserView) {
	linked := true
	infoID, prefectureID := uint(3), uint(13)
	phone, gender, town, prefecture := "09012345678", "male", "千代田", "東京都"
	birthday := time.Date(2008, 4, 1, 0, 0, 0, 0, time.UTC)

	detail := authentication.UserDetail{
		AccountID: 7, Email: "a@example.com", RoleID: 2, RoleName: "teacher", AccountLinked: &linked,
		HighSchool: &authentication.HighSchoolSummary{
			ID: 4, Name: "高校", SchoolCode: "S1", CSVManaged: true,
		},
		Grade: &authentication.GradeSummary{ID: 6, Year: 2, DisplayName: "2年"},
		Profile: authentication.ProfileSummary{
			Name: "山田太郎", NameKana: "ヤマダタロウ", PersonalInfoID: &infoID, PhoneNumber: &phone,
			Birthday: &birthday, Gender: &gender, ProfileCompleted: true,
			Address: &authentication.AddressView{
				ID: 5, PostalCode: "100-0001", City: "千代田区", Town: &town,
				PrefectureID: &prefectureID, PrefectureName: &prefecture,
			},
		},
		TeacherPermission: &authentication.TeacherPermissionSummary{
			ID: 8, GradeScope: "own_grade", ManageOtherTeachers: true,
		},
	}

	view := profile.CurrentUserView{
		ID: 7, Name: "山田太郎", NameKana: "ヤマダタロウ", Email: "a@example.com",
		ProfileCompleted: true, AccountLinked: &linked,
		UserPersonalInfo: &profile.PersonalInfoView{
			ID: 3, PhoneNumber: &phone, Birthday: &birthday, Gender: &gender,
		},
		TeacherPermission: &profile.TeacherPermissionView{
			ID: 8, GradeScope: "own_grade", ManageOtherTeachers: true,
		},
		UserRole:   profile.UserRoleView{ID: 2, Name: "teacher"},
		HighSchool: &profile.HighSchoolView{ID: 4, Name: "高校", CSVManaged: true},
		Address: &profile.AddressView{
			ID: 5, PostalCode: "100-0001", City: "千代田区", Town: &town,
			PrefectureID: &prefectureID, PrefectureName: &prefecture,
		},
		Grade: &profile.GradeView{ID: 6, Year: 2, DisplayName: "2年"},
	}

	return detail, view
}

func TestCurrentUserReader(t *testing.T) {
	t.Run("12項目を詰め替える", func(t *testing.T) {
		detail, want := fullUserDetail()
		getter := &fakeUserDetailGetter{detail: detail}

		got, err := (&currentUserReader{getter: getter}).FindCurrentUser(context.Background(), 7)

		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FindCurrentUser() = %+v, %v, want %+v", got, err, want)
		}

		if !reflect.DeepEqual(getter.accountIDs, []uint{7}) {
			t.Errorf("呼び出しの accountID = %v, want [7]", getter.accountIDs)
		}
	})

	t.Run("未設定の項目はnilにする", func(t *testing.T) {
		getter := &fakeUserDetailGetter{detail: authentication.UserDetail{AccountID: 7}}

		got, err := (&currentUserReader{getter: getter}).FindCurrentUser(context.Background(), 7)

		want := profile.CurrentUserView{ID: 7}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FindCurrentUser() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failure := errors.New("db error")
		reader := &currentUserReader{getter: &fakeUserDetailGetter{err: failure}}

		_, err := reader.FindCurrentUser(context.Background(), 7)

		if !errors.Is(err, failure) {
			t.Errorf("FindCurrentUser() error = %v, want %v", err, failure)
		}
	})
}
