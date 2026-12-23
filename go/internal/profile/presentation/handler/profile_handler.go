// Package handler は、profile Context のHandlerを提供します。
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

const unauthenticatedMessage = "ログインしてください"

// japanStandardTime は日本時間です。日本には夏時間が無いため、固定のオフセットで表します。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// ProfileHandler は、プロフィールの更新のHandlerです。
type ProfileHandler struct {
	db           *gorm.DB
	accounts     *application.ProfileAccountStore
	infos        *application.PersonalInfoStore
	addresses    application.AddressDirectory
	currentUsers application.CurrentUserReader
	// now は現在時刻を返します。テストで差し替えます。
	now func() time.Time
}

// NewProfileHandler は ProfileHandler を返します。
func NewProfileHandler(
	db *gorm.DB,
	accounts *application.ProfileAccountStore,
	infos *application.PersonalInfoStore,
	addresses application.AddressDirectory,
	currentUsers application.CurrentUserReader,
) *ProfileHandler {
	return &ProfileHandler{
		db: db, accounts: accounts, infos: infos, addresses: addresses,
		currentUsers: currentUsers, now: time.Now,
	}
}

// UpdateProfile は、ログイン中のユーザー自身の氏名・氏名カナ・住所・個人情報を、全項目置換で更新し、
// 更新後のユーザー情報一式を返します（PATCH /api/v1/profile）。
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	ctx := c.Request.Context()

	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(unauthorizedError{})

		return
	}

	req, err := bindRequest(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	account, info, addressInvalid := buildModels(user.AccountID, req)
	if err = h.validateInput(c, account, info, addressInvalid); err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.validateUserRules(c, account); err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.save(c, account, info); err != nil {
		_ = c.Error(err)

		return
	}

	view, err := h.currentUsers.FindCurrentUser(ctx, user.AccountID)
	if err != nil {
		_ = c.Error(fmt.Errorf("更新後のユーザー情報の取得に失敗しました: %w", err))

		return
	}

	c.JSON(http.StatusOK, response.NewUserEnvelope(view))
}

// bindRequest は、リクエストボディを読みます。
// 本文が空、またはオブジェクトでない場合は、すべて未指定の入力として扱います。
// JSONとして読めない場合は422にします。
func bindRequest(c *gin.Context) (request.UpdateProfileRequest, error) {
	var req request.UpdateProfileRequest

	err := c.ShouldBindJSON(&req)

	var typeErr *json.UnmarshalTypeError
	if err != nil && !errors.Is(err, io.EOF) && !errors.As(err, &typeErr) {
		return request.UpdateProfileRequest{}, apperror.NewValidation(
			[]apperror.FieldError{{Message: err.Error()}},
		)
	}

	return req, nil
}

// unauthorizedError は、ログインしていないことを表す401のエラーです。
// 認証Middlewareが先に未認証を拒否するため、current user が無いのは、
// ルートにMiddlewareを付け忘れた場合です。そのときも未認証のまま処理を進めません。
type unauthorizedError struct{}

func (unauthorizedError) Error() string { return unauthenticatedMessage }

func (unauthorizedError) StatusCode() int { return http.StatusUnauthorized }

func (unauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }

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

// validateInput は、氏名→氏名カナ→電話番号→性別→住所→生年月日の順に検証し、
// 失敗したものをすべて ProfileValidationError にして返します。
// 住所の確認の失敗など、検証以外の失敗は、そのまま返します。
func (h *ProfileHandler) validateInput(
	c *gin.Context,
	account *application.ProfileAccount,
	info *application.PersonalInfo,
	addressInvalid bool,
) error {
	var errs []error

	errs = appendErr(errs, account.ValidateName())
	errs = appendErr(errs, account.ValidateNameKana())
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
// 実在しなければ ErrAddressNotFound を返します。確認自体の失敗は、2番目の戻り値で返します。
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

// today は、日本時間の今日の日付（時刻は0時）を返します。
func (h *ProfileHandler) today() time.Time {
	n := h.now().In(japanStandardTime)

	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, japanStandardTime)
}

// validateUserRules は、更新前のユーザーの情報をもとに、氏名カナの長さ、高校・学年の設定、
// 学級と学年の一致を検証し、失敗したものをすべて ProfileValidationError にして返します。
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
		HasHighSchool:      view.HighSchool != nil,
		HasGrade:           view.Grade != nil,
		GradeID:            current.GradeID,
		SchoolClassGradeID: classGradeID,
	})...)

	if len(errs) > 0 {
		return application.NewProfileValidationError(errs)
	}

	return nil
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

func appendErr(errs []error, err error) []error {
	if err == nil {
		return errs
	}

	return append(errs, err)
}
