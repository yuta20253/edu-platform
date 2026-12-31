// Package repository は teacher-permission Context の Repository Interface を定義します。
package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// TeacherPermissionRecord は、教員1人の権限と、一覧・詳細に表示する付帯情報です。
// 権限レコードの無い教員も表します。その場合 Permission は nil です。
type TeacherPermissionRecord struct {
	TeacherID       uint
	Permission      *entity.TeacherPermission
	TeacherName     string
	TeacherNameKana string
}

// PermissionRef は、所属校を問わず参照する権限の値です。氏名・版は含みません。
type PermissionRef struct {
	ID                  uint
	GradeScope          valueobject.GradeScope
	ManageOtherTeachers valueobject.ManageOtherTeachersFlag
}

// TeacherPermissionRepository は教員の権限の永続化を担います。
// 更新してよいかの判断は行いません（Domain Service の責務です）。
type TeacherPermissionRepository interface {
	// ListBySchool は、同校の有効な教員を name_kana 昇順で返します。
	//
	// 概要:
	// 権限レコードの無い教員も含みます。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - highSchoolID: 高校の識別子
	//   - page: ページ番号
	//   - perPage: 1ページの件数
	//
	// 戻り値:
	//   - []TeacherPermissionRecord: 指定したページの教員と権限の記録
	//   - int: 絞り込みに一致する総件数
	//   - error: 失敗の内容
	ListBySchool(
		ctx context.Context, highSchoolID uint, page, perPage int,
	) (records []TeacherPermissionRecord, totalCount int, err error)

	// FindByTeacherID は、同校の有効な教員を返します。
	//
	// 概要:
	// 権限レコードが無くても返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - highSchoolID: 高校の識別子
	//   - teacherID: 教員の識別子
	//
	// 戻り値:
	//   - *TeacherPermissionRecord: 教員と権限の記録。教員が見つからなければ nil
	//   - error: 失敗の内容
	FindByTeacherID(
		ctx context.Context, highSchoolID, teacherID uint,
	) (*TeacherPermissionRecord, error)

	// Update は、権限を更新します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - permission: 更新する権限。LockVersion が更新条件の版です
	//
	// 戻り値:
	//   - error: 失敗の内容
	//
	// エラー:
	//   - ErrOptimisticLockConflict: permission.LockVersion が現在の版と一致しない
	Update(ctx context.Context, permission *entity.TeacherPermission) error

	// FindGradeScopeByTeacherID は、所属校を問わず grade_scope を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - teacherID: 教員の識別子
	//
	// 戻り値:
	//   - *valueobject.GradeScope: grade_scope。レコードが無ければ nil
	//   - error: 失敗の内容
	FindGradeScopeByTeacherID(ctx context.Context, teacherID uint) (*valueobject.GradeScope, error)

	// FindManageOtherTeachersByTeacherID は、所属校を問わず manage_other_teachers を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - teacherID: 教員の識別子
	//
	// 戻り値:
	//   - bool: manage_other_teachers の値。レコードが無ければ偽
	//   - error: 失敗の内容
	FindManageOtherTeachersByTeacherID(ctx context.Context, teacherID uint) (bool, error)

	// FindPermissionByTeacherID は、所属校を問わず権限を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - teacherID: 教員の識別子
	//
	// 戻り値:
	//   - *PermissionRef: 権限。レコードが無ければ nil
	//   - error: 失敗の内容
	FindPermissionByTeacherID(ctx context.Context, teacherID uint) (*PermissionRef, error)
}
