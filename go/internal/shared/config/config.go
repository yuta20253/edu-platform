// Package config は環境変数からアプリケーションの設定値を読み込みます。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config はアプリケーション全体で共有する設定値です。
type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	Port       string
	LogLevel   string
	AppEnv     string
	// FrontendURL はフロントエンドのURLです。招待メールのリンクの基点に使います。
	FrontendURL string
	// RedisURL は Redis の接続先です。環境変数 REDIS_URL から読み込みます。
	RedisURL string
	// JWTSecretKey はJWTの署名鍵です。環境変数 DEVISE_JWT_SECRET_KEY から読み込みます。
	JWTSecretKey string
	// SecretKeyBase はリセットトークンのダイジェスト用の鍵です。環境変数 SECRET_KEY_BASE から読み込みます。
	SecretKeyBase string
}

// Load は、環境変数から設定値を読み込みます。
//
// 戻り値:
//   - *Config: 設定値
//   - error: 失敗の内容
//
// エラー:
//   - DB_PORT を整数として読み込めないエラー
func Load() (*Config, error) {
	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		return nil, fmt.Errorf("DB_PORTの読み込みに失敗しました: %w", err)
	}

	return &Config{
		DBHost:      os.Getenv("DB_HOST"),
		DBPort:      dbPort,
		DBUser:      os.Getenv("DB_USER"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DBName:      os.Getenv("DB_NAME"),
		Port:        os.Getenv("PORT"),
		LogLevel:    os.Getenv("LOG_LEVEL"),
		AppEnv:      os.Getenv("APP_ENV"),
		FrontendURL: os.Getenv("FRONTEND_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),

		JWTSecretKey:  os.Getenv("DEVISE_JWT_SECRET_KEY"),
		SecretKeyBase: os.Getenv("SECRET_KEY_BASE"),
	}, nil
}

// ValidateAuthKeys は、認証用の鍵（JWTSecretKey・SecretKeyBase）が空でないことを検証します。
//
// 概要:
// 空白のみの値も空とみなし、空の項目の環境変数名をすべてエラーに含めます（鍵の値は含めません）。
// 認証を配線する起動処理（main）が起動時に呼びます。Load では必須にしません。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 鍵が設定されていないエラー: いずれかの鍵が空か空白のみ
func (c *Config) ValidateAuthKeys() error {
	var missing []string

	if strings.TrimSpace(c.JWTSecretKey) == "" {
		missing = append(missing, "DEVISE_JWT_SECRET_KEY")
	}

	if strings.TrimSpace(c.SecretKeyBase) == "" {
		missing = append(missing, "SECRET_KEY_BASE")
	}

	if len(missing) > 0 {
		return fmt.Errorf("認証用の鍵が設定されていません: %s", strings.Join(missing, ", "))
	}

	return nil
}
