package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/profile"
)

// profileFinder は、アダプタが使う profile の操作です。本番では *profile.Context を渡します。
type profileFinder interface {
	FindProfileSummary(ctx context.Context, userID uint) (profile.ProfileSummary, error)
}

type profileReader struct {
	finder profileFinder
}

// NewProfileReader は、profile を参照する ProfileReader を返します。
func NewProfileReader(finder profileFinder) application.ProfileReader {
	return &profileReader{finder: finder}
}

// FindProfileSummary は、ユーザーのプロフィールの概要を返します。
//
// 概要:
// 氏名・個人情報・住所と、プロフィールの登録が完了しているかを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - application.ProfileSummary: プロフィールの概要
//   - error: 失敗の内容
func (r *profileReader) FindProfileSummary(
	ctx context.Context,
	userID uint,
) (application.ProfileSummary, error) {
	s, err := r.finder.FindProfileSummary(ctx, userID)
	if err != nil {
		return application.ProfileSummary{}, fmt.Errorf("プロフィールの取得に失敗しました: %w", err)
	}

	summary := application.ProfileSummary{
		Name:             s.Name,
		NameKana:         s.NameKana,
		PersonalInfoID:   s.PersonalInfoID,
		PhoneNumber:      s.PhoneNumber,
		Birthday:         s.Birthday,
		Gender:           s.Gender,
		ProfileCompleted: s.ProfileCompleted,
	}

	if a := s.Address; a != nil {
		summary.Address = &application.AddressView{
			ID:             a.ID,
			PostalCode:     a.PostalCode,
			City:           a.City,
			Town:           a.Town,
			PrefectureID:   a.PrefectureID,
			PrefectureName: a.PrefectureName,
		}
	}

	return summary, nil
}
