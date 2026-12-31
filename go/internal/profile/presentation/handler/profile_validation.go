package handler

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
)

// japanStandardTime は日本時間です。日本には夏時間が無いため、固定のオフセットで表します。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// validateInput は、入力を検証します。
//
// 概要:
// 氏名→氏名カナ→電話番号→性別→住所→生年月日の順に検証し、失敗したものをすべて返します。
// 住所の確認の失敗など、検証以外の失敗は、そのまま返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - account: 検証するユーザー
//   - info: 検証する個人情報
//   - addressInvalid: 住所IDが実在しない値なら真
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *ProfileValidationError: 検証に失敗した
func (h *ProfileHandler) validateInput(
	c *gin.Context,
	account *application.ProfileAccount,
	info *application.PersonalInfo,
	addressInvalid bool,
) error {
	var errs []error

	errs = appendErr(errs, account.ValidateName())
	errs = append(errs, account.ValidateNameKana()...)
	errs = appendErr(errs, info.ValidatePhoneNumber())
	errs = appendErr(errs, info.ValidateGender())

	addressErr, err := h.checkAddress(c, account.AddressID, addressInvalid)
	if err != nil {
		return err
	}
	errs = appendErr(errs, addressErr)
	errs = appendErr(errs, info.ValidateBirthday(h.today()))

	if len(errs) > 0 {
		return application.NewProfileValidationError(errs)
	}

	return nil
}

// checkAddress は、住所が指定されている場合に、実在することを確かめます。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - id: 住所の識別子
//   - invalid: 住所IDが実在しない値なら真
//
// 戻り値:
//   - error: 検証の失敗。実在しなければ ErrAddressNotFound
//   - error: 確認自体の失敗
func (h *ProfileHandler) checkAddress(
	c *gin.Context,
	id *uint,
	invalid bool,
) (validation, failure error) {
	if invalid {
		return application.ErrAddressNotFound, nil
	}

	if id == nil {
		return nil, nil
	}

	exists, err := h.addresses.ExistsAddress(c.Request.Context(), *id)
	if err != nil {
		return nil, fmt.Errorf("住所の確認に失敗しました: %w", err)
	}

	if !exists {
		return application.ErrAddressNotFound, nil
	}

	return nil, nil
}

// today は、日本時間の今日の日付を返します。
//
// 戻り値:
//   - time.Time: 今日の日付（時刻は0時）
func (h *ProfileHandler) today() time.Time {
	n := h.now().In(japanStandardTime)

	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, japanStandardTime)
}

// validateUserRules は、更新前のユーザーの情報をもとに検証します。
//
// 概要:
// 氏名カナの長さ、高校・学年の設定、学級と学年の一致を検証し、失敗したものをすべて返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - account: 検証するユーザー
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *ProfileValidationError: 検証に失敗した
func (h *ProfileHandler) validateUserRules(
	c *gin.Context,
	account *application.ProfileAccount,
) error {
	ctx := c.Request.Context()

	view, err := h.currentUsers.FindCurrentUser(ctx, account.UserID)
	if err != nil {
		return fmt.Errorf("更新前のユーザー情報の取得に失敗しました: %w", err)
	}

	current, err := h.accounts.FindByUserID(ctx, account.UserID)
	if err != nil {
		return err
	}

	var classGradeID *uint
	if current.SchoolClassID != nil {
		classGradeID, err = h.accounts.SchoolClassGradeID(ctx, *current.SchoolClassID)
		if err != nil {
			return err
		}
	}

	errs := appendErr(nil, account.ValidateNameKanaLength())
	errs = append(errs, application.ValidateUserRules(application.UserRuleFacts{
		Role:               view.UserRole.Name,
		HasHighSchool:      current.HighSchoolID != nil,
		HasGrade:           current.GradeID != nil,
		GradeID:            current.GradeID,
		SchoolClassGradeID: classGradeID,
	})...)

	if len(errs) > 0 {
		return application.NewProfileValidationError(errs)
	}

	return nil
}

func appendErr(errs []error, err error) []error {
	if err == nil {
		return errs
	}

	return append(errs, err)
}
