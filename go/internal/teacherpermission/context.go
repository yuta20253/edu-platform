// Package teacherpermission は、教員の権限（学年の閲覧範囲・他教員の管理権限）を管理する
// teacher-permission Context です。同校の教員の権限の一覧・詳細・更新と、
// 他Contextへ公開する権限の参照を提供します。
package teacherpermission

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

// TeacherPermissionView は、他Contextへ渡す教員の権限設定です。application の型を再公開します。
type TeacherPermissionView = application.TeacherPermissionView

// Context は、teacher-permission Context の依存関係と公開操作を持ちます。
type Context struct {
	handler     *handler.TeacherPermissionHandler
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
}

// NewContext は、teacher-permission Context を組み立てます。
func NewContext(
	db *gorm.DB,
	userContext *user.Context,
	masterDataContext *masterdata.Context,
) *Context {
	teacherRole, err := user.RoleName(user.RoleTeacher)
	if err != nil {
		panic(fmt.Sprintf("教員の役割の整数を取得できません: %v", err))
	}

	permissions := gormrepo.NewTeacherPermissionRepository(db, teacherRole)
	users := contextadapter.NewUserDirectory(userContext)
	grades := contextadapter.NewGradeDirectory(masterDataContext)

	h := handler.NewTeacherPermissionHandler(
		usecase.NewListTeacherPermissionsUseCase(permissions, users, grades),
		usecase.NewShowTeacherPermissionUseCase(permissions, users),
		usecase.NewUpdateTeacherPermissionUseCase(
			permissions, users, &service.TeacherPermissionUpdateGuard{},
			gormtx.NewTransactionManager(db),
		),
	)

	return &Context{handler: h, permissions: permissions, users: users}
}

// RegisterRoutes は、/teacher/permissions の3エンドポイントを rg（/api/v1のグループ）へ登録します。
//
// 引数:
//   - rg: 登録先のグループ
//   - auth: 認証Middleware
//   - requireTeacher: teacher ロールの確認Middleware
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireTeacher gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireTeacher, c.handler)
}

// FindGradeRestriction は、指定した教員の閲覧を制限する学年の識別子を返します。
//
// 概要:
// grade_scope が own_grade であれば、その教員自身の担当学年の識別子を返します。
// 所属校・有効性は確認しません。呼び出し元が自校の教員のIDを渡します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 教員の識別子
//
// 戻り値:
//   - *uint: 担当学年の識別子。all_grades、権限レコードが無い、ユーザーが見つからない、
//     または担当学年が未設定の場合は nil
//   - error: 失敗の内容
func (c *Context) FindGradeRestriction(ctx context.Context, userID uint) (*uint, error) {
	scope, err := c.permissions.FindGradeScopeByTeacherID(ctx, userID)
	if err != nil || scope == nil || scope.IsAllGrades() {
		return nil, err
	}

	attrs, err := c.users.GetUserAttributes(ctx, []uint{userID})
	if err != nil || len(attrs) == 0 {
		return nil, err
	}

	return attrs[0].GradeID, nil
}

// HasManageOtherTeachersPermission は、指定した教員が manage_other_teachers を持つかを返します。
//
// 概要:
// 所属校・有効性は確認しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - teacherID: 教員の識別子
//
// 戻り値:
//   - bool: 持っていれば真。権限レコードが無い場合は偽
//   - error: 失敗の内容
func (c *Context) HasManageOtherTeachersPermission(
	ctx context.Context,
	teacherID uint,
) (bool, error) {
	return c.permissions.FindManageOtherTeachersByTeacherID(ctx, teacherID)
}

// FindTeacherPermission は、指定した教員の権限設定（id・grade_scope・manage_other_teachers）を返します。
//
// 概要:
// 所属校・有効性は確認しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - teacherID: 教員の識別子
//
// 戻り値:
//   - *TeacherPermissionView: 権限設定。権限レコードが無い場合は nil
//   - error: 失敗の内容
func (c *Context) FindTeacherPermission(
	ctx context.Context,
	teacherID uint,
) (*TeacherPermissionView, error) {
	ref, err := c.permissions.FindPermissionByTeacherID(ctx, teacherID)
	if err != nil || ref == nil {
		return nil, err
	}

	return &TeacherPermissionView{
		ID:                  ref.ID,
		GradeScope:          ref.GradeScope.String(),
		ManageOtherTeachers: ref.ManageOtherTeachers.CanManage(),
	}, nil
}
