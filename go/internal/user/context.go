// Package user はユーザー基盤（user Context）です。ユーザー情報の参照、招待経路でのアカウント作成、
// 生徒番号の発行、招待メールの送信依頼を、他Contextへの公開操作として提供します。
// HTTPエンドポイントを持たない内部専用Contextです。
package user

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue/worker"
	"github.com/yuta20253/edu-platform/go/internal/user/application"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure/mail"
)

// 公開操作の入出力の型です（application/dto.go・dependency.go の再公開）。
type (
	UserAttributes            = application.UserAttributes
	Role                      = application.Role
	SearchCondition           = application.SearchCondition
	DeactivatedScope          = application.DeactivatedScope
	AggregateUnit             = application.AggregateUnit
	CountResult               = application.CountResult
	CreateStudentAccountInput = application.CreateStudentAccountInput
	CreateTeacherAccountInput = application.CreateTeacherAccountInput
	CreateAdminAccountInput   = application.CreateAdminAccountInput
	TokenIssuer               = application.TokenIssuer
	SchoolCodeReader          = application.SchoolCodeReader
	DeliveryMode              = application.DeliveryMode
	InvitationResult          = application.InvitationResult
)

// 公開操作の定数です（application/dto.go の再公開）。
const (
	RoleAdmin    = application.RoleAdmin
	RoleStudent  = application.RoleStudent
	RoleTeacher  = application.RoleTeacher
	RoleGuardian = application.RoleGuardian

	ActiveOnly         = application.ActiveOnly
	IncludeDeactivated = application.IncludeDeactivated

	AggregateNone         = application.AggregateNone
	AggregateByRole       = application.AggregateByRole
	AggregateByHighSchool = application.AggregateByHighSchool
	AggregateByGrade      = application.AggregateByGrade

	DeliveryEnqueue   = application.DeliveryEnqueue
	DeliveryImmediate = application.DeliveryImmediate

	InvitationSent    = application.InvitationSent
	InvitationFailed  = application.InvitationFailed
	InvitationSkipped = application.InvitationSkipped
)

// InvitationEmailJobType は招待メール送信ジョブの種別です。main.go がハンドラの登録に使います。
const InvitationEmailJobType = infrastructure.InvitationEmailJobType

// RoleName は、役割に対応する user_roles.name の整数を返します。
//
// 概要:
// application.RoleName の再公開です。
//
// 引数:
//   - role: 役割
//
// 戻り値:
//   - int32: user_roles.name の整数
//   - error: 失敗の内容
func RoleName(role Role) (int32, error) { return application.RoleName(role) }

// Context は他Contextへ公開する操作の入口です。HTTPのHandlerを持ちません。
type Context struct {
	svc *application.Service
}

// NewContext は依存関係を組み立てます（規約14）。logger は規約14の NewContext(db, logger) の形に合わせて
// 受け取りますが、本Contextはログを出さないため使いません（ログは呼び出し元が出します）。
// JobPublisher は worker.NewPublisher(db) から、Mailer は frontendURL と何も送らない NopSender から
// 組み立てます（メールの実送信は行いません）。
// 他Contextへの依存（TokenIssuer・SchoolCodeReader）は、相手Contextの実装が未完のため引数で受け取ります。
func NewContext(
	db *gorm.DB,
	_ *slog.Logger,
	tokenIssuer TokenIssuer,
	schoolCodeReader SchoolCodeReader,
	frontendURL string,
) *Context {
	svc := application.NewService(db, worker.NewPublisher(db),
		tokenIssuer, schoolCodeReader, newMailer(frontendURL))

	return &Context{svc: svc}
}

// newMailer は招待メールの Mailer を組み立てます。送信は何も送らない NopSender に委ねます。
func newMailer(frontendURL string) application.Mailer {
	return mail.NewInvitationMailer(frontendURL, mail.NopSender{})
}

// InvitationEmailHandler は、招待メール送信ジョブ（種別 user_invitation_email）のハンドラを返します。
//
// 概要:
// main.go が jobqueue.HandlerMap へ登録します。
//
// 戻り値:
//   - jobqueue.Handler: ジョブのハンドラ
func (c *Context) InvitationEmailHandler() jobqueue.Handler {
	return c.svc.HandleInvitationEmailJob
}

// GetUserAttributes は、指定したユーザーの基本属性を取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: ユーザーの識別子の一覧
//
// 戻り値:
//   - []UserAttributes: ユーザーの基本属性の一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrUserIDsRequired: userIDs が空
func (c *Context) GetUserAttributes(ctx context.Context, userIDs []uint) ([]UserAttributes, error) {
	return c.svc.GetUserAttributes(ctx, userIDs)
}

// FindUserByEmail は、メールアドレスに一致するユーザーを1件取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - email: メールアドレス
//
// 戻り値:
//   - UserAttributes: 一致したユーザーの基本属性
//   - bool: 該当しなければ偽
//   - error: 失敗の内容
//
// エラー:
//   - ErrLookupEmailRequired: email が空（空白のみを含む）
func (c *Context) FindUserByEmail(
	ctx context.Context,
	email string,
) (attrs UserAttributes, found bool, err error) {
	return c.svc.FindUserByEmail(ctx, email)
}

// SearchUsers は、条件に一致するユーザーの一覧を ID 昇順で取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cond: 検索条件
//
// 戻り値:
//   - []UserAttributes: ユーザーの基本属性の一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrDeactivatedScopeRequired: Deactivated が指定されていない
//   - ErrSearchConditionRequired: 絞り込み条件がいずれも無い
func (c *Context) SearchUsers(ctx context.Context, cond SearchCondition) ([]UserAttributes, error) {
	return c.svc.SearchUsers(ctx, cond)
}

// CountUsers は、条件に一致するユーザーの人数を数えます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cond: 検索条件
//   - unit: 集計の単位
//
// 戻り値:
//   - []CountResult: 人数の一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrDeactivatedScopeRequired: Deactivated が指定されていない
func (c *Context) CountUsers(
	ctx context.Context,
	cond SearchCondition,
	unit AggregateUnit,
) ([]CountResult, error) {
	return c.svc.CountUsers(ctx, cond, unit)
}

// CreateStudentAccount は、生徒アカウント本体を作成し、招待メールの送信を依頼します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: 生徒アカウントの入力値
//
// 戻り値:
//   - UserAttributes: 作成したユーザーの基本属性
//   - error: 失敗の内容
//
// エラー:
//   - ValidationError（422）: 入力の不備、または使用済みのメールアドレス
func (c *Context) CreateStudentAccount(
	ctx context.Context,
	in CreateStudentAccountInput,
) (UserAttributes, error) {
	return c.svc.CreateStudentAccount(ctx, in)
}

// CreateTeacherAccount は、教員アカウント本体を、指定された初期状態で作成します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: 教員アカウントの入力値と初期状態
//
// 戻り値:
//   - UserAttributes: 作成したユーザーの基本属性
//   - error: 失敗の内容
//
// エラー:
//   - ErrPendingInvitationRequired: PendingInvitation が nil
//   - ErrSendInvitationEmailRequired: SendInvitationEmail が nil
//   - ValidationError（422）: 入力の不備、または使用済みのメールアドレス
func (c *Context) CreateTeacherAccount(
	ctx context.Context,
	in CreateTeacherAccountInput,
) (UserAttributes, error) {
	return c.svc.CreateTeacherAccount(ctx, in)
}

// CreateAdminAccount は、管理者アカウント本体を、招待待ちで作成し招待メールの送信を依頼します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: メールアドレスと氏名
//
// 戻り値:
//   - UserAttributes: 作成したユーザーの基本属性
//   - error: 失敗の内容
//
// エラー:
//   - ValidationError（422）: 入力の不備、または使用済みのメールアドレス
func (c *Context) CreateAdminAccount(
	ctx context.Context,
	in CreateAdminAccountInput,
) (UserAttributes, error) {
	return c.svc.CreateAdminAccount(ctx, in)
}

// IssueStudentNumber は、生徒に一意の生徒番号を割り当てます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - string: 生徒番号
//   - error: 失敗の内容
func (c *Context) IssueStudentNumber(ctx context.Context, highSchoolID uint) (string, error) {
	return c.svc.IssueStudentNumber(ctx, highSchoolID)
}

// RequestInvitationEmail は、指定したユーザーへ招待メールを送ります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 送り先のユーザーの識別子
//   - mode: 送信の方式
//
// 戻り値:
//   - InvitationResult: 送信の結果
//   - error: 失敗の内容
//
// エラー:
//   - ErrUserIDRequired: userID が0
//   - ErrDeliveryModeRequired: mode が未指定
func (c *Context) RequestInvitationEmail(
	ctx context.Context,
	userID uint,
	mode DeliveryMode,
) (InvitationResult, error) {
	return c.svc.RequestInvitationEmail(ctx, userID, mode)
}
