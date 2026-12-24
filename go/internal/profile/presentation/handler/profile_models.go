package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/request"
)

// buildModels は、リクエストから ProfileAccount・PersonalInfo を組み立てます。
// 住所IDが指定されていて、0以下または int64 に入らない値の場合は、addressInvalid が真です。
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

// addressIDOf は、住所IDを返します。未指定なら nil です。
// 0以下、または int64 に入らない値は、実在しない住所として invalid を真にします。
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

// save は、既存の個人情報があればその行を引き継いで、プロフィールを更新します。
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
