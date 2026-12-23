// Package application は profile Context の共通の型・Store・他Contextへの依存を持ちます。
//
// プロフィールの更新で読み書きする users・user_personal_infos の GORM モデルと、
// そのフォーマット検証・プロフィール完了の判定を持ちます。
package application
