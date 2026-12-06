// Package config は環境変数からアプリケーションの設定値を読み込みます。
package config

import (
	"fmt"
	"os"
	"strconv"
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
	// JWTSecretKey はJWTの署名鍵です。環境変数 DEVISE_JWT_SECRET_KEY から読み込みます。
	JWTSecretKey string
	// SecretKeyBase はリセットトークンのダイジェスト用の鍵です。環境変数 SECRET_KEY_BASE から読み込みます。
	SecretKeyBase string
}

// Load は環境変数から設定値を読み込みます。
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

		JWTSecretKey:  os.Getenv("DEVISE_JWT_SECRET_KEY"),
		SecretKeyBase: os.Getenv("SECRET_KEY_BASE"),
	}, nil
}
