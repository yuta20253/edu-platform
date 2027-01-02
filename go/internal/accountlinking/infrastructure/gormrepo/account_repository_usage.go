package gormrepo

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// usageData は、利用データを確認する表と、利用者の識別子の列の組です。
type usageData struct {
	table  string
	column string
	// excludesDeleted は、論理削除した行を数えないかです。
	excludesDeleted bool
}

// usageDataList は、利用者に紐づくデータを持つ表の一覧です。
// 利用者を参照する関連を追加したら、ここにも足します。
var usageDataList = []usageData{
	{table: "user_personal_infos", column: "user_id"},
	{table: "user_overall_question_stats", column: "user_id"},
	{table: "teacher_permissions", column: "user_id"},
	{table: "goals", column: "user_id", excludesDeleted: true},
	{table: "draft_tasks", column: "user_id"},
	{table: "tasks", column: "user_id", excludesDeleted: true},
	{table: "study_logs", column: "user_id"},
	{table: "reflections", column: "user_id"},
	{table: "question_histories", column: "user_id"},
	{table: "user_subject_question_stats", column: "user_id"},
	{table: "user_unit_question_stats", column: "user_id"},
	{table: "teacher_grades", column: "user_id"},
	{table: "teacher_school_classes", column: "user_id"},
	{table: "import_histories", column: "user_id"},
	{table: "announcements", column: "publisher_id"},
	{table: "teacher_notifications", column: "sender_user_id"},
	{table: "teacher_notifications", column: "receiver_user_id"},
	{table: "school_class_requests", column: "applicant_id"},
	{table: "school_class_requests", column: "approver_id"},
	{table: "interview_requests", column: "student_id"},
	{table: "interview_requests", column: "teacher_id"},
	{table: "announcement_targets", column: "user_id"},
}

// ExistsUsageData は、アカウントに紐づく利用データがあるかを返します。
//
// 概要:
// 利用者との関連ごとに存在を確認し、1件でも見つかれば打ち切ります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - candidateUserID: 統合元の利用者の識別子
//
// 戻り値:
//   - bool: 1件でもあれば真
//   - error: 失敗の内容
func (r *accountRepository) ExistsUsageData(
	ctx context.Context,
	candidateUserID uint,
) (bool, error) {
	for _, data := range usageDataList {
		query := gormtx.DBFromContext(ctx, r.db).
			Table(data.table).
			Select("1").
			Where(data.column+" = ?", candidateUserID)
		if data.excludesDeleted {
			query = query.Where("deleted_at IS NULL")
		}

		var found []int
		if err := query.Limit(1).Scan(&found).Error; err != nil {
			return false, fmt.Errorf("利用データ(%s)の確認に失敗しました: %w", data.table, err)
		}
		if len(found) > 0 {
			return true, nil
		}
	}

	return false, nil
}
