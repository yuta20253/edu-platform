package config

import (
	"strings"
	"testing"
)

func TestConfig_ValidateAuthKeys(t *testing.T) {
	const (
		jwtName  = "DEVISE_JWT_SECRET_KEY"
		baseName = "SECRET_KEY_BASE"
	)

	tests := []struct {
		name         string
		jwtKey       string
		secretBase   string
		wantErr      bool
		wantContains []string
		wantAbsent   []string
	}{
		{
			name:       "両方の鍵が設定されているとnilになる",
			jwtKey:     "jwt-secret",
			secretBase: "secret-key-base",
		},
		{
			name:         "JWTの鍵が空だとエラーになる",
			jwtKey:       "",
			secretBase:   "secret-key-base",
			wantErr:      true,
			wantContains: []string{jwtName},
			wantAbsent:   []string{baseName, "secret-key-base"},
		},
		{
			name:         "SecretKeyBaseが空だとエラーになる",
			jwtKey:       "jwt-secret",
			secretBase:   "",
			wantErr:      true,
			wantContains: []string{baseName},
			wantAbsent:   []string{jwtName, "jwt-secret"},
		},
		{
			name:         "両方空だとどちらの環境変数名も含むエラーになる",
			wantErr:      true,
			wantContains: []string{jwtName, baseName},
		},
		{
			name:         "空白のみの鍵は空とみなしてエラーになる",
			jwtKey:       "   ",
			secretBase:   "\t\n",
			wantErr:      true,
			wantContains: []string{jwtName, baseName},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{JWTSecretKey: tt.jwtKey, SecretKeyBase: tt.secretBase}

			err := c.ValidateAuthKeys()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("ValidateAuthKeys() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateAuthKeys() error = nil, want error")
			}

			for _, s := range tt.wantContains {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q does not contain %q", err.Error(), s)
				}
			}

			for _, s := range tt.wantAbsent {
				if strings.Contains(err.Error(), s) {
					t.Errorf("error %q must not contain %q", err.Error(), s)
				}
			}
		})
	}
}
