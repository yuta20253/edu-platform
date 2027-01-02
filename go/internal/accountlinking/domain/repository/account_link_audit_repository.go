package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
)

// AccountLinkAuditRepository は、連携の試行の記録を保存します。
type AccountLinkAuditRepository interface {
	// Save は、試行の結果を記録します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - audit: 記録する内容
	//
	// 戻り値:
	//   - error: 失敗の内容
	Save(ctx context.Context, audit *entity.AccountLinkAudit) error
}
