package security_test

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

const jwtTestSecret = "test-secret-key"

// 検証側が使うインターフェースを実装していることを、コンパイル時に確かめる。
var (
	_ usecase.TokenIssuer   = (*security.JWTTokenIssuer)(nil)
	_ usecase.TokenVerifier = (*security.JWTTokenVerifier)(nil)
)

// issueToken は、JWTTokenIssuer で accountID・jti のトークンを発行します。
func issueToken(t *testing.T, secret string, accountID uint, jti string) string {
	t.Helper()

	token, _, err := security.NewJWTTokenIssuer(secret).Issue(context.Background(), accountID, jti)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	return token
}

// signToken は、claims を method と key で署名したトークンを返します。
func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()

	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	return token
}

// validClaims は、移行前のバックエンドが発行していたclaimと同じ形（aud が null）の、有効なclaimを返します。
func validClaims() jwt.MapClaims {
	now := time.Now()

	return jwt.MapClaims{
		"sub": "7",
		"scp": "user",
		"aud": nil,
		"jti": "jti-1",
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
}

func TestJWTTokenIssuer_Issue(t *testing.T) {
	t.Run("claimがRails現行と同じ", testIssueClaims)
	t.Run("有効期限は発行から1日で戻り値のExpiresAtと一致する", testIssueExpiresAt)
}

// claimがRails現行と同じ
func testIssueClaims(t *testing.T) {
	before := time.Now().Add(-time.Second)
	raw := issueToken(t, jwtTestSecret, 7, "jti-1")
	after := time.Now().Add(time.Second)

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return []byte(jwtTestSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !parsed.Valid {
		t.Fatalf("ParseWithClaims() = (%v, %v), want 有効なHS256のトークン", parsed, err)
	}

	if claims["sub"] != "7" || claims["scp"] != "user" || claims["jti"] != "jti-1" {
		t.Errorf("claims = %v, want sub=7・scp=user・jti=jti-1", claims)
	}
	if _, has := claims["aud"]; has {
		t.Errorf("claims = %v, want aud を含めない", claims)
	}

	iat, exp := numericClaim(t, claims.GetIssuedAt), numericClaim(t, claims.GetExpirationTime)
	if iat.Before(before.Truncate(time.Second)) || iat.After(after) {
		t.Errorf("iat = %v, want 発行時刻（%v〜%v）", iat, before, after)
	}
	if exp.Sub(iat) != 24*time.Hour {
		t.Errorf("exp - iat = %v, want 24h", exp.Sub(iat))
	}
}

// 有効期限は発行から1日で戻り値のExpiresAtと一致する
func testIssueExpiresAt(t *testing.T) {
	before := time.Now()
	issuer := security.NewJWTTokenIssuer(jwtTestSecret)
	raw, expiresAt, err := issuer.Issue(context.Background(), 7, "jti-1")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims := jwt.MapClaims{}
	if _, _, err = jwt.NewParser().ParseUnverified(raw, claims); err != nil {
		t.Fatalf("ParseUnverified() error = %v", err)
	}

	if want := numericClaim(t, claims.GetExpirationTime); !expiresAt.Equal(want) {
		t.Errorf("ExpiresAt = %v, want トークンのexp %v", expiresAt, want)
	}
	if d := expiresAt.Sub(before); d < 24*time.Hour-time.Second || d > 24*time.Hour+2*time.Second {
		t.Errorf("ExpiresAt - 発行前 = %v, want 約1日", d)
	}
}

// numericClaim は、get が返す数値の日時のclaimを time.Time にします。無ければテストを止めます。
func numericClaim(t *testing.T, get func() (*jwt.NumericDate, error)) time.Time {
	t.Helper()

	v, err := get()
	if err != nil || v == nil {
		t.Fatalf("claim = (%v, %v), want 数値の日時", v, err)
	}

	return v.Time
}

func TestJWTTokenVerifier_Verify(t *testing.T) {
	t.Run("発行したトークンが検証できる", testVerifyIssuedToken)
	t.Run("署名鍵が違うとokfalse", testVerifyWrongKey)
	t.Run("有効期限切れでokfalse", testVerifyExpired)
	t.Run("expが無いとokfalse", testVerifyNoExpiration)
	t.Run("scpがuserでないとokfalse", testVerifyWrongScope)
	t.Run("algがnone・HS256以外でokfalse", testVerifyWrongAlgorithm)
	t.Run("subが数値でないとokfalse", testVerifyNonNumericSubject)
	t.Run("Rails現行が発行する形のトークンが検証できる", testVerifyRailsShapedToken)
	t.Run("トークンの形式が不正だとokfalse", testVerifyMalformedToken)
}

// 発行したトークンが検証できる
func testVerifyIssuedToken(t *testing.T) {
	raw := issueToken(t, jwtTestSecret, 7, "jti-1")

	got, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw)

	if !ok || got != (usecase.TokenClaims{AccountID: 7, JTI: "jti-1"}) {
		t.Errorf("Verify() = (%+v, %v), want ({7 jti-1}, true)", got, ok)
	}
}

// 署名鍵が違うとokfalse
func testVerifyWrongKey(t *testing.T) {
	raw := issueToken(t, "another-secret-key", 7, "jti-1")

	got, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw)

	if ok || got != (usecase.TokenClaims{}) {
		t.Errorf("Verify() = (%+v, %v), want (零値, false)", got, ok)
	}
}

// 有効期限切れでokfalse
func testVerifyExpired(t *testing.T) {
	claims := validClaims()
	claims["iat"] = time.Now().Add(-2 * time.Hour).Unix()
	claims["exp"] = time.Now().Add(-time.Hour).Unix()
	raw := signToken(t, jwt.SigningMethodHS256, []byte(jwtTestSecret), claims)

	if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
		t.Error("Verify() ok = true, want false")
	}
}

// expが無いとokfalse
func testVerifyNoExpiration(t *testing.T) {
	claims := validClaims()
	delete(claims, "exp")
	raw := signToken(t, jwt.SigningMethodHS256, []byte(jwtTestSecret), claims)

	if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
		t.Error("Verify() ok = true, want false")
	}
}

// scpがuserでないとokfalse
func testVerifyWrongScope(t *testing.T) {
	for name, scp := range map[string]any{"別の値": "admin", "空": "", "無い": nil} {
		t.Run(name, func(t *testing.T) {
			claims := validClaims()
			if scp == nil {
				delete(claims, "scp")
			} else {
				claims["scp"] = scp
			}
			raw := signToken(t, jwt.SigningMethodHS256, []byte(jwtTestSecret), claims)

			if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
				t.Error("Verify() ok = true, want false")
			}
		})
	}
}

// algがnone・HS256以外でokfalse
func testVerifyWrongAlgorithm(t *testing.T) {
	key := []byte(jwtTestSecret)
	tests := map[string]string{
		"none":  signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()),
		"HS384": signToken(t, jwt.SigningMethodHS384, key, validClaims()),
		"HS512": signToken(t, jwt.SigningMethodHS512, key, validClaims()),
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
				t.Error("Verify() ok = true, want false")
			}
		})
	}
}

// subが数値でないとokfalse
func testVerifyNonNumericSubject(t *testing.T) {
	for _, sub := range []string{"abc", "", "-1", "1.5", "+7", "7 "} {
		t.Run(sub, func(t *testing.T) {
			claims := validClaims()
			claims["sub"] = sub
			raw := signToken(t, jwt.SigningMethodHS256, []byte(jwtTestSecret), claims)

			if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
				t.Error("Verify() ok = true, want false")
			}
		})
	}
}

// Rails現行が発行する形のトークンが検証できる
func testVerifyRailsShapedToken(t *testing.T) {
	raw := signToken(t, jwt.SigningMethodHS256, []byte(jwtTestSecret), validClaims())

	got, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw)

	if !ok || got != (usecase.TokenClaims{AccountID: 7, JTI: "jti-1"}) {
		t.Errorf("Verify() = (%+v, %v), want ({7 jti-1}, true)", got, ok)
	}
}

// トークンの形式が不正だとokfalse
func testVerifyMalformedToken(t *testing.T) {
	for name, raw := range map[string]string{"空": "", "ドットが無い": "abc", "base64でない": "a.b.c"} {
		t.Run(name, func(t *testing.T) {
			if _, ok := security.NewJWTTokenVerifier(jwtTestSecret).Verify(raw); ok {
				t.Error("Verify() ok = true, want false")
			}
		})
	}
}
