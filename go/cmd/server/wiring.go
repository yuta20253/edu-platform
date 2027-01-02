package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/dashboard"
	"github.com/yuta20253/edu-platform/go/internal/drafttask"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/studylog"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

// 認可のモデルとポリシーのファイルです。作業ディレクトリ（go/ の直下）から読みます。
const (
	casbinModelPath  = "model.conf"
	casbinPolicyPath = "configs/casbin_policy.csv"
)

// app は、router と worker が共有する、組み立て済みの Context と認可の enforcer です。
type app struct {
	enforcer             *casbin.Enforcer
	masterDataCtx        *masterdata.Context
	userCtx              *user.Context
	teacherPermissionCtx *teacherpermission.Context
	profileCtx           *profile.Context
	authCtx              *authentication.Context
	curriculumCtx        *curriculum.Context
	goalManagementCtx    *goalmanagement.Context
	taskManagementCtx    *taskmanagement.Context
	draftTaskCtx         *drafttask.Context
	questionAnsweringCtx *questionanswering.Context
	studyLogCtx          *studylog.Context
	dashboardCtx         *dashboard.Context
}

// assemble は、各 Context を組み立てます。
//
// 概要:
// authentication は profile と teacher-permission を使い、profile と user は authentication の
// 操作を使います。依存が輪にならないように、profile と user へ渡すアダプタを先に作り、
// 最後に authentication の Context を差し込みます。task-management と question-answering も
// 互いを使うため、同じように後から差し込みます。
//
// 引数:
//   - cfg: アプリの設定
//   - logger: ログの出力先
//   - db: DB接続
//   - redisClient: Redis のクライアント
//
// 戻り値:
//   - *app: 組み立てたアプリ
//   - error: 失敗の内容
func assemble(
	cfg *config.Config, logger *slog.Logger, db *gorm.DB, redisClient *redis.Client,
) (*app, error) {
	enforcer, err := casbin.NewEnforcer(casbinModelPath, casbinPolicyPath)
	if err != nil {
		return nil, fmt.Errorf("認可の設定の読み込みに失敗しました: %w", err)
	}

	issuer := &tokenIssuer{}
	reader := &currentUserReader{}

	masterDataCtx := masterdata.NewContext(db, logger)
	userCtx := newUserContext(db, logger, cfg, issuer)
	teacherPermissionCtx := teacherpermission.NewContext(db, userCtx, masterDataCtx)
	profileCtx := profile.NewContext(db, masterDataCtx, reader)

	authCtx, err := authentication.NewContext(
		db, cfg, logger, profileCtx, masterDataCtx,
		newTeacherPermissionReader(teacherPermissionCtx),
	)
	if err != nil {
		return nil, err
	}

	issuer.issuer = authCtx
	reader.getter = authCtx

	taskUnits := newCurriculumTaskUnitDirectory()
	curriculumCtx := curriculum.NewContext(db, taskUnits)
	taskDirectory := newGoalTaskDirectory()
	goalManagementCtx := goalmanagement.NewContext(db, taskDirectory, curriculumCtx)
	startedUnits := newTaskStartedUnitDirectory()
	taskManagementCtx := taskmanagement.NewContext(
		db, goalManagementCtx, newTaskUnitDirectory(curriculumCtx), startedUnits,
	)
	questionAnsweringCtx := questionanswering.NewContext(
		db, logger, redisClient, time.Now, taskManagementCtx, curriculumCtx, goalManagementCtx,
	)
	startedUnits.questionAnsweringContext = questionAnsweringCtx
	taskDirectory.taskContext = taskManagementCtx
	taskUnits.taskContext = taskManagementCtx

	return &app{
		enforcer:             enforcer,
		masterDataCtx:        masterDataCtx,
		userCtx:              userCtx,
		teacherPermissionCtx: teacherPermissionCtx,
		profileCtx:           profileCtx,
		authCtx:              authCtx,
		curriculumCtx:        curriculumCtx,
		goalManagementCtx:    goalManagementCtx,
		taskManagementCtx:    taskManagementCtx,
		draftTaskCtx:         drafttask.NewContext(db, goalManagementCtx, curriculumCtx),
		questionAnsweringCtx: questionAnsweringCtx,
		studyLogCtx:          studylog.NewContext(db, taskManagementCtx),
		dashboardCtx:         dashboard.NewContext(logger, goalManagementCtx, questionAnsweringCtx),
	}, nil
}

// newUserContext は user Context を組み立てます。SchoolCodeReader（master-data）は
// 公開操作が無いため、「未実装」エラーを返す実装を渡します。
func newUserContext(
	db *gorm.DB,
	logger *slog.Logger,
	cfg *config.Config,
	issuer user.TokenIssuer,
) *user.Context {
	return user.NewContext(db, logger, issuer, unimplementedSchoolCodeReader{}, cfg.FrontendURL)
}
