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

// UpdateProfile は、ログイン中のユーザー自身のプロフィールを更新します（PATCH /api/v1/profile）。
//
// 概要:
// 氏名・氏名カナ・住所・個人情報を全項目置換で更新し、更新後のユーザー情報一式を返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無いか、アカウントが存在しないか、guardian ロール
//   - 422: JSONとして読めないか、入力の検証に失敗した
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
//
// 概要:
// 本文が空、またはオブジェクトでない場合は、すべて未指定の入力として扱います。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - request.UpdateProfileRequest: 更新の入力
//   - error: 失敗の内容
//
// エラー:
//   - 422: JSONとして読めない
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
