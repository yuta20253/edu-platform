package infrastructure

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrateForTest は、テスト用に users・user_roles のテーブルを AutoMigrate で用意します。
//
// 概要:
// application のテストが使います。本番コードからは呼びません（Gorm規約「7. マイグレーション」）。
//
// 引数:
//   - db: テスト用のDB接続
//
// 戻り値:
//   - error: 失敗の内容
func MigrateForTest(db *gorm.DB) error {
	if err := db.AutoMigrate(&userRoleModel{}, &userModel{}); err != nil {
		return fmt.Errorf("テスト用テーブルの作成に失敗しました: %w", err)
	}

	return nil
}
