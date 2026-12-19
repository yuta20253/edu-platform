// Package response は authentication Context のレスポンス本文の型を定義します。
package response

import "github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"

// UserResponse はユーザー情報一式です。
type UserResponse struct{}

// UserEnvelope は {"user": {...}} の形のレスポンスです。
type UserEnvelope struct{}

// NewUserResponse は dto.UserDetail から UserResponse を組み立てます。
func NewUserResponse(dto.UserDetail) UserResponse { return UserResponse{} }

// NewUserEnvelope は dto.UserDetail から UserEnvelope を組み立てます。
func NewUserEnvelope(dto.UserDetail) UserEnvelope { return UserEnvelope{} }
