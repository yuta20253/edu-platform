package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/request"
)

// buildModels は、リクエストから ProfileAccount・PersonalInfo を組み立てます。
//
// 引数:
//   - userID: ユーザーの識別子
//   - req: 更新の入力
//
// 戻り値:
//   - *application.ProfileAccount: ユーザー
//   - *application.PersonalInfo: 個人情報
//   - bool: 住所IDが指定されていて、0以下または int64 に入らない値の場合は真
func buildModels(
	userID uint,
	req request.UpdateProfileRequest,
) (account *application.ProfileAccount, info *application.PersonalInfo, addressInvalid bool) {
	addressID, addressInvalid := addressIDOf(req.AddressID)

	account = &application.ProfileAccount{
		UserID:    userID,
		Name:      stringOrEmpty(req.Name.Ptr()),
		NameKana:  stringOrEmpty(req.NameKana.Ptr()),
		AddressID: addressID,
	}
	info = &application.PersonalInfo{
		UserID:      userID,
		PhoneNumber: req.PhoneNumber.Ptr(),
		Birthday:    req.Birthday.Time(),
		Gender:      application.Gender(stringOrEmpty(req.Gender.Ptr())),
	}

	return account, info, addressInvalid
}

func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// addressIDOf は、住所IDを返します。
//
// 概要:
// 0以下、または int64 に入らない値は、実在しない住所として invalid を真にします。
//
// 引数:
//   - i: 住所IDの入力
//
// 戻り値:
//   - *uint: 住所ID。未指定なら nil
//   - bool: 実在しない住所の値なら真
func addressIDOf(i request.LooseInt) (id *uint, invalid bool) {
	n := i.Int()
	if n == nil {
		return nil, false
	}

	if n.Sign() <= 0 || !n.IsInt64() {
		return nil, true
	}

	v := uint(n.Int64())

	return &v, false
}

// save は、プロフィールを更新します。
//
// 概要:
// 既存の個人情報があればその行を引き継ぎます。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - account: 更新後の値を持つユーザー
//   - info: 更新後の値を持つ個人情報
//
// 戻り値:
//   - error: 失敗の内容
func (h *ProfileHandler) save(
	c *gin.Context,
	account *application.ProfileAccount,
	info *application.PersonalInfo,
) error {
	ctx := c.Request.Context()

	existing, err := h.infos.FindByUserID(ctx, account.UserID)
	if err != nil {
		return err
	}

	if existing != nil {
		info.ID = existing.ID
	}

	return application.UpdateProfile(ctx, h.db, account, info)
}
