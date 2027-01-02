package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

type accountLinkAuditRepository struct {
	db *gorm.DB
}

// NewAccountLinkAuditRepository は AccountLinkAuditRepository を返します。
func NewAccountLinkAuditRepository(db *gorm.DB) repository.AccountLinkAuditRepository {
	return &accountLinkAuditRepository{db: db}
}

// Save は、試行の結果を記録します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - audit: 記録する内容
//
// 戻り値:
//   - error: 失敗の内容
func (r *accountLinkAuditRepository) Save(
	ctx context.Context, audit *entity.AccountLinkAudit,
) error {
	m := fromEntity(audit)
	if err := gormtx.DBFromContext(ctx, r.db).Create(&m).Error; err != nil {
		return fmt.Errorf("アカウント連携の監査ログの保存に失敗しました: %w", err)
	}

	return nil
}

// fromEntity は、監査ログを保存する行に変換します。
//
// 引数:
//   - audit: 監査ログ
//
// 戻り値:
//   - AccountLinkAuditModel: 保存する行
func fromEntity(audit *entity.AccountLinkAudit) AccountLinkAuditModel {
	return AccountLinkAuditModel{
		ID:            audit.ID(),
		UserID:        audit.UserID(),
		MergedUserID:  audit.MergedUserID(),
		StudentNumber: audit.StudentNumber().String(),
		HighSchoolID:  audit.HighSchoolID(),
		GradeID:       audit.GradeID(),
		SchoolClassID: audit.SchoolClassID(),
		Result:        audit.Result().String(),
		CreatedAt:     audit.CreatedAt(),
	}
}
