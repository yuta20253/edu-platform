package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/request"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100

	unauthenticatedMessage = "ログインしてください"
	missingKeyMessage      = "必須パラメータ「teacher_permission」がありません"
	malformedBodyMessage   = "リクエストの形式が正しくありません"
)

// currentUser は、current user を取り出します。無い場合は401にして、ok を偽にします。
// 認証Middlewareが先に未認証を拒否するため、無いのはルートにMiddlewareを付け忘れた場合です。
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(unauthorizedError{})
	}

	return user, ok
}

// teacherIDParam は、パスの id を読みます。1以上の整数でなければ、対象を特定できないため
// 404にして、ok を偽にします。
func teacherIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = c.Error(usecase.ErrTargetTeacherNotFound)

		return 0, false
	}

	return uint(id), true
}

// perPage は、per_page を読みます。1以上の整数でなければ既定値、上限を超えれば上限にします。
func perPage(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultPerPage
	}

	return min(n, maxPerPage)
}

// bindBody は、リクエストボディを読み、入力の形式を検証します。
// teacher_permission キーが無い（本文が空を含む）場合と、JSONとして読めない場合は400
// （Rails現行の ParseError と同じ）、値の型や必須の検証に失敗した場合は422です。
func bindBody(c *gin.Context) (*request.UpdateTeacherPermissionBody, error) {
	var req request.UpdateTeacherPermissionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, missingKeyError{}
		}

		return nil, toBindError(err)
	}

	if req.TeacherPermission == nil {
		return nil, missingKeyError{}
	}

	return req.TeacherPermission, nil
}

// fieldNames は、検証エラーの Go のフィールド名と、JSONのキーの対応です。
var fieldNames = map[string]string{
	"GradeScope":          "grade_scope",
	"ManageOtherTeachers": "manage_other_teachers",
}

// toBindError は、バインドの失敗をエラーにします。
// JSONとして読めない場合は400、型が違う値と必須の欠落は422です。
// encoding/json の文言や Go の型名は、利用者に返しません。
func toBindError(err error) error {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return malformedBodyError{}
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		name := typeErr.Field
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}

		return apperror.NewValidation([]apperror.FieldError{
			{Field: name, Message: name + "の形式が正しくありません"},
		})
	}

	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return malformedBodyError{}
	}

	return toValidationError(verrs)
}

// toValidationError は、必須の検証の失敗を422のエラーにします。
func toValidationError(verrs validator.ValidationErrors) error {
	fields := make([]apperror.FieldError, 0, len(verrs))
	for _, verr := range verrs {
		name, ok := fieldNames[verr.Field()]
		if !ok {
			name = verr.Field()
		}

		fields = append(fields, apperror.FieldError{Field: name, Message: name + "は必須です"})
	}

	return apperror.NewValidation(fields)
}

// missingKeyError は、teacher_permission キーが無いときの400のエラーです。
type missingKeyError struct{}

func (missingKeyError) Error() string { return missingKeyMessage }

func (missingKeyError) StatusCode() int { return http.StatusBadRequest }

func (missingKeyError) LogLevel() slog.Level { return slog.LevelInfo }

// malformedBodyError は、本文がJSONとして読めないときの400のエラーです。
type malformedBodyError struct{}

func (malformedBodyError) Error() string { return malformedBodyMessage }

func (malformedBodyError) StatusCode() int { return http.StatusBadRequest }

func (malformedBodyError) LogLevel() slog.Level { return slog.LevelInfo }

// unauthorizedError は、ログインしていないことを表す401のエラーです。
type unauthorizedError struct{}

func (unauthorizedError) Error() string { return unauthenticatedMessage }

func (unauthorizedError) StatusCode() int { return http.StatusUnauthorized }

func (unauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }
