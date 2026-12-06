package middleware_test

import (
	"errors"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

type authCase struct {
	name          string
	verify        *verifyRecorder
	header        string
	cookie        *http.Cookie
	wantStatus    int
	wantBody      string
	wantCalls     int
	wantToken     string
	wantHandler   bool
	wantUserFound bool
}

var (
	validUser    = currentuser.User{AccountID: 5, Role: "student"}
	validCookie  = &http.Cookie{Name: "access_token", Value: "cookie-token"}
	internalBody = `{"errors":["internal server error"]}`
)

func authAcceptedCases() []authCase {
	return []authCase{
		{name: "Bearerトークンがverifyへ渡り、後続ハンドラがユーザーを読める",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer header-token",
			wantStatus: http.StatusOK, wantCalls: 1, wantToken: "header-token",
			wantHandler: true, wantUserFound: true},
		{name: "ヘッダーが無くCookieがあればCookieの値がverifyへ渡る",
			verify: &verifyRecorder{user: validUser, ok: true}, cookie: validCookie,
			wantStatus: http.StatusOK, wantCalls: 1, wantToken: "cookie-token",
			wantHandler: true, wantUserFound: true},
		{name: "ヘッダーとCookieの両方があればヘッダーが優先される",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer header-token",
			cookie: validCookie, wantStatus: http.StatusOK, wantCalls: 1,
			wantToken: "header-token", wantHandler: true, wantUserFound: true},
	}
}

func authRejectedCases() []authCase {
	return []authCase{
		{name: "AuthorizationがBearer以外ならCookieがあってもトークン無しとして401",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Basic abc",
			cookie: validCookie, wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "Bearerの後ろが空ならトークン無しとして401",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer ",
			cookie: validCookie, wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "トークンが無いとverifyを呼ばず401",
			verify:     &verifyRecorder{user: validUser, ok: true},
			wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "verifyがok == falseなら401でハンドラは呼ばれない",
			verify: &verifyRecorder{ok: false}, header: "Bearer header-token",
			wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody,
			wantCalls: 1, wantToken: "header-token"},
		{name: "verifyがerrorを返すとErrorHandlerにより500になる",
			verify: &verifyRecorder{err: errors.New("db down")}, header: "Bearer header-token",
			wantStatus: http.StatusInternalServerError, wantBody: internalBody,
			wantCalls: 1, wantToken: "header-token"},
	}
}
