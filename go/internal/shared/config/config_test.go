package config

import (
	"strings"
	"testing"
)

type loadCase struct {
	name    string
	env     map[string]string
	want    Config
	wantErr bool
}

func validEnv() map[string]string {
	return map[string]string{
		"DB_HOST":      "db",
		"DB_PORT":      "3306",
		"DB_USER":      "root",
		"DB_PASSWORD":  "password",
		"DB_NAME":      "myapp_development",
		"PORT":         "8080",
		"LOG_LEVEL":    "debug",
		"APP_ENV":      "development",
		"FRONTEND_URL": "http://localhost:3000",
		"REDIS_URL":    "redis://redis:6379/0",

		"DEVISE_JWT_SECRET_KEY": "jwt-secret",
		"SECRET_KEY_BASE":       "secret-key-base",
	}
}

func loadCases() []loadCase {
	return []loadCase{
		{
			name: "すべての環境変数が設定されていると読み込める",
			env:  validEnv(),
			want: Config{
				DBHost:        "db",
				DBPort:        3306,
				DBUser:        "root",
				DBPassword:    "password",
				DBName:        "myapp_development",
				Port:          "8080",
				LogLevel:      "debug",
				AppEnv:        "development",
				FrontendURL:   "http://localhost:3000",
				RedisURL:      "redis://redis:6379/0",
				JWTSecretKey:  "jwt-secret",
				SecretKeyBase: "secret-key-base",
			},
		},
		{
			name: "認証用の鍵が未設定でも読み込める",
			env:  withEnv(withEnv(validEnv(), "DEVISE_JWT_SECRET_KEY", ""), "SECRET_KEY_BASE", ""),
			want: Config{
				DBHost:      "db",
				DBPort:      3306,
				DBUser:      "root",
				DBPassword:  "password",
				DBName:      "myapp_development",
				Port:        "8080",
				LogLevel:    "debug",
				AppEnv:      "development",
				FrontendURL: "http://localhost:3000",
				RedisURL:    "redis://redis:6379/0",
			},
		},
		{
			name:    "DB_PORTが数値でないとエラーになる",
			env:     withEnv(validEnv(), "DB_PORT", "abc"),
			wantErr: true,
		},
		{
			name:    "DB_PORTが未設定だとエラーになる",
			env:     withEnv(validEnv(), "DB_PORT", ""),
			wantErr: true,
		},
	}
}

func TestLoad(t *testing.T) {
	for _, tt := range loadCases() {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			got, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load() error = nil, want error")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() error = %v, want nil", err)
			}

			if *got != tt.want {
				t.Errorf("Load() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func withEnv(base map[string]string, key, value string) map[string]string {
	m := make(map[string]string, len(base))
	for k, v := range base {
		m[k] = v
	}

	m[key] = value

	return m
}

func TestValidateAuthKeys(t *testing.T) {
	tests := []struct {
		name          string
		jwtSecretKey  string
		secretKeyBase string
		wantErr       bool
		wantContains  []string
	}{
		{name: "両方の鍵が設定されていれば通る", jwtSecretKey: "jwt-secret", secretKeyBase: "secret-key-base"},
		{name: "JWTの署名鍵が空だとエラーになる", jwtSecretKey: "", secretKeyBase: "secret-key-base",
			wantErr: true, wantContains: []string{"DEVISE_JWT_SECRET_KEY"}},
		{name: "SECRET_KEY_BASEが空だとエラーになる", jwtSecretKey: "jwt-secret", secretKeyBase: "",
			wantErr: true, wantContains: []string{"SECRET_KEY_BASE"}},
		{name: "空白のみの鍵はエラーになる", jwtSecretKey: "  \t", secretKeyBase: " ",
			wantErr: true, wantContains: []string{"DEVISE_JWT_SECRET_KEY", "SECRET_KEY_BASE"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{JWTSecretKey: tt.jwtSecretKey, SecretKeyBase: tt.secretKeyBase}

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

			for _, name := range tt.wantContains {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error = %q, want it to contain %q", err.Error(), name)
				}
			}
		})
	}
}

func TestValidateAuthKeys_ErrorOmitsKeyValues(t *testing.T) {
	c := &Config{JWTSecretKey: "", SecretKeyBase: "very-secret-value"}

	err := c.ValidateAuthKeys()
	if err == nil {
		t.Fatalf("ValidateAuthKeys() error = nil, want error")
	}

	if strings.Contains(err.Error(), "very-secret-value") {
		t.Errorf("error = %q, 鍵の値を含んでいる", err.Error())
	}

	if strings.Contains(err.Error(), "SECRET_KEY_BASE") {
		t.Errorf("error = %q, 設定済みの鍵の名前まで含んでいる", err.Error())
	}
}
