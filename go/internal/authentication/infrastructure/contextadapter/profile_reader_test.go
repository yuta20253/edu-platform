package contextadapter_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/profile"
)

// fakeProfileFinder は、呼び出された userID を記録し、用意した結果を返します。
type fakeProfileFinder struct {
	summary profile.ProfileSummary
	err     error
	userIDs []uint
}

func (f *fakeProfileFinder) FindProfileSummary(
	_ context.Context, userID uint,
) (profile.ProfileSummary, error) {
	f.userIDs = append(f.userIDs, userID)

	return f.summary, f.err
}

func TestProfileReader_FindProfileSummary(t *testing.T) {
	t.Run("すべての項目を変換して返す", func(t *testing.T) {
		infoID, prefectureID := uint(3), uint(13)
		phone, gender, town, prefecture := "09012345678", "male", "千代田", "東京都"
		birthday := time.Date(2008, 4, 1, 0, 0, 0, 0, time.UTC)
		finder := &fakeProfileFinder{summary: profile.ProfileSummary{
			Name: "山田太郎", NameKana: "ヤマダタロウ", PersonalInfoID: &infoID, PhoneNumber: &phone,
			Birthday: &birthday, Gender: &gender, ProfileCompleted: true,
			Address: &profile.AddressView{
				ID: 5, PostalCode: "100-0001", City: "千代田区", Town: &town,
				PrefectureID: &prefectureID, PrefectureName: &prefecture,
			},
		}}

		got, err := contextadapter.NewProfileReader(finder).FindProfileSummary(context.Background(), 7)

		want := application.ProfileSummary{
			Name: "山田太郎", NameKana: "ヤマダタロウ", PersonalInfoID: &infoID, PhoneNumber: &phone,
			Birthday: &birthday, Gender: &gender, ProfileCompleted: true,
			Address: &application.AddressView{
				ID: 5, PostalCode: "100-0001", City: "千代田区", Town: &town,
				PrefectureID: &prefectureID, PrefectureName: &prefecture,
			},
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FindProfileSummary() = %+v, %v, want %+v", got, err, want)
		}

		if !reflect.DeepEqual(finder.userIDs, []uint{7}) {
			t.Errorf("呼び出しの userID = %v, want [7]", finder.userIDs)
		}
	})

	t.Run("未登録の項目はnilのまま返す", func(t *testing.T) {
		finder := &fakeProfileFinder{summary: profile.ProfileSummary{Name: "山田太郎"}}

		got, err := contextadapter.NewProfileReader(finder).FindProfileSummary(context.Background(), 7)

		want := application.ProfileSummary{Name: "山田太郎"}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FindProfileSummary() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failure := errors.New("db error")
		finder := &fakeProfileFinder{err: failure}

		_, err := contextadapter.NewProfileReader(finder).FindProfileSummary(context.Background(), 7)

		if !errors.Is(err, failure) {
			t.Errorf("FindProfileSummary() error = %v, want %v", err, failure)
		}
	})
}
