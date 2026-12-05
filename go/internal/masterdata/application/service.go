// Package application は、master-data Context の業務操作（Transaction Script）を提供します。
package application

import "gorm.io/gorm"

// Service は、master-data Context の業務操作が使う依存を保持します。
type Service struct {
	db *gorm.DB
}

// NewService は Service を返します。
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}
