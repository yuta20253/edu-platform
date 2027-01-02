// Package testdb は、テスト専用DBへの接続・Railsのスキーマと同じテーブルの作成・
// テストごとのトランザクションを提供します。
//
// テストからのみimportします。本番コードからは使いません。
package testdb

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Table は、CreateTables・Insert で扱うテーブルの識別子です。
type Table string

const (
	// Prefectures は prefectures テーブルです。
	Prefectures Table = "prefectures"
	// Addresses は addresses テーブルです。
	Addresses Table = "addresses"
	// HighSchools は high_schools テーブルです。
	HighSchools Table = "high_schools"
	// Grades は grades テーブルです。
	Grades Table = "grades"
	// SchoolClasses は school_classes テーブルです。
	SchoolClasses Table = "school_classes"
	// UserRoles は user_roles テーブルです。
	UserRoles Table = "user_roles"
	// Users は users テーブルです。
	Users Table = "users"
	// UserPersonalInfos は user_personal_infos テーブルです。
	UserPersonalInfos Table = "user_personal_infos"
	// TeacherPermissions は teacher_permissions テーブルです。
	TeacherPermissions Table = "teacher_permissions"
	// Subjects は subjects テーブルです。
	Subjects Table = "subjects"
	// Courses は courses テーブルです。
	Courses Table = "courses"
	// Units は units テーブルです。
	Units Table = "units"
	// Questions は questions テーブルです。
	Questions Table = "questions"
	// QuestionChoices は question_choices テーブルです。
	QuestionChoices Table = "question_choices"
	// QuestionHints は question_hints テーブルです。
	QuestionHints Table = "question_hints"
	// QuestionExplanations は question_explanations テーブルです。
	QuestionExplanations Table = "question_explanations"
	// Goals は goals テーブルです。
	Goals Table = "goals"
	// Tasks は tasks テーブルです。
	Tasks Table = "tasks"
	// TaskUnits は task_units テーブルです。
	TaskUnits Table = "task_units"
	// QuestionHistories は question_histories テーブルです。
	QuestionHistories Table = "question_histories"
	// DraftTasks は draft_tasks テーブルです。
	DraftTasks Table = "draft_tasks"
	// DraftTaskUnits は draft_task_units テーブルです。
	DraftTaskUnits Table = "draft_task_units"
	// StudyLogs は study_logs テーブルです。
	StudyLogs Table = "study_logs"
	// AccountLinkAudits は account_link_audits テーブルです。
	AccountLinkAudits Table = "account_link_audits"
	// UserOverallQuestionStats は user_overall_question_stats テーブルです。
	UserOverallQuestionStats Table = "user_overall_question_stats"
	// Reflections は reflections テーブルです。
	Reflections Table = "reflections"
	// UserSubjectQuestionStats は user_subject_question_stats テーブルです。
	UserSubjectQuestionStats Table = "user_subject_question_stats"
	// UserUnitQuestionStats は user_unit_question_stats テーブルです。
	UserUnitQuestionStats Table = "user_unit_question_stats"
	// TeacherGrades は teacher_grades テーブルです。
	TeacherGrades Table = "teacher_grades"
	// TeacherSchoolClasses は teacher_school_classes テーブルです。
	TeacherSchoolClasses Table = "teacher_school_classes"
	// ImportHistories は import_histories テーブルです。
	ImportHistories Table = "import_histories"
	// Announcements は announcements テーブルです。
	Announcements Table = "announcements"
	// TeacherNotifications は teacher_notifications テーブルです。
	TeacherNotifications Table = "teacher_notifications"
	// SchoolClassRequests は school_class_requests テーブルです。
	SchoolClassRequests Table = "school_class_requests"
	// InterviewRequests は interview_requests テーブルです。
	InterviewRequests Table = "interview_requests"
	// AnnouncementTargets は announcement_targets テーブルです。
	AnnouncementTargets Table = "announcement_targets"
)

// RequireDSN は、環境変数 TEST_DATABASE_DSN を返します。
//
// 概要:
// DSNを解釈できない場合や、DB名が "_test" で終わらない場合は t.Fatalf します
// （ホスト名やパスワードなど、DB名以外の "test" では通しません）。
// このパッケージの Open を使わずに自前で接続するテストも、接続の前にこの関数で確かめます。
//
// 引数:
//   - t: 実行中のテスト
//
// 戻り値:
//   - string: テスト用DBのDSN
func RequireDSN(t testing.TB) string {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		// DSNにはパスワードが含まれるため、文言には出さない
		t.Fatalf("TEST_DATABASE_DSNがテスト用DB（DB名が_testで終わる）を指していません")
	}

	return dsn
}

// Open は、テスト専用DBへ新しい接続を開きます。
//
// 概要:
// 接続先は環境変数 TEST_DATABASE_DSN です。DSNの検査は RequireDSN と同じです。
// 接続はテストの終了時に閉じます。
//
// 引数:
//   - t: 実行中のテスト
//
// 戻り値:
//   - *gorm.DB: DB接続
func Open(t testing.TB) *gorm.DB {
	t.Helper()

	dsn := RequireDSN(t)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("テスト用DBへの接続に失敗しました: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("テスト用DBの接続の取得に失敗しました: %v", err)
	}
	t.Cleanup(func() {
		// テストが自ら閉じた接続を再度閉じてもエラーにならない
		if err := sqlDB.Close(); err != nil {
			t.Errorf("テスト用DBの接続を閉じられませんでした: %v", err)
		}
	})

	return db
}

// CreateTables は、指定されたテーブルを CREATE TABLE IF NOT EXISTS で作ります。
//
// 概要:
// 外部キーの参照先のテーブルも含め、参照先から順に作ります。
// MySQLのDDLは暗黙のコミットを起こすため、トランザクションの外で呼びます。
//
// 引数:
//   - t: 実行中のテスト
//   - db: DB接続
//   - tables: 作るテーブル
func CreateTables(t testing.TB, db *gorm.DB, tables ...Table) {
	t.Helper()

	var created []Table
	for _, table := range tables {
		created = createTable(t, db, table, created)
	}
}

// createTable は、table の参照先を先に作ってから table を作ります。
//
// 引数:
//   - t: 実行中のテスト
//   - db: DB接続
//   - table: 作るテーブル
//   - created: 作成済みのテーブル
//
// 戻り値:
//   - []Table: 作ったテーブルを加えた一覧
func createTable(t testing.TB, db *gorm.DB, table Table, created []Table) []Table {
	t.Helper()

	if slices.Contains(created, table) {
		return created
	}

	ddl, refs := definition(t, table)
	for _, ref := range refs {
		created = createTable(t, db, ref, created)
	}

	if err := db.Exec(ddl).Error; err != nil {
		t.Fatalf("%sの作成に失敗しました: %v", table, err)
	}
	requireColumns(t, db, table, ddl)

	return append(created, table)
}

// columnDefinition は、CREATE TABLE 文の列の定義（`列名` 型）にあたる部分です。
// インデックス（KEY `名前` (...)）や外部キー（CONSTRAINT `名前` FOREIGN KEY ...）には当たりません。
var columnDefinition = regexp.MustCompile(
	"`(\\w+)` (?:bigint|int|tinyint|varchar|datetime|text|date|decimal)\\b",
)

// requireColumns は、DB に実在する table が ddl の列をすべて持つことを確かめます。
//
// 概要:
// CREATE TABLE IF NOT EXISTS は、同名のテーブルが既にあると何もしません。
// 以前のテスト用ヘルパーが作った簡易な定義のテーブルが残っていると、
// 新しい定義が適用されないまま後続のテストが列の不足で落ちるため、ここで原因を伝えて止めます。
//
// 引数:
//   - t: 実行中のテスト
//   - db: DB接続
//   - table: 確かめるテーブル
//   - ddl: テーブルの CREATE TABLE 文
func requireColumns(t testing.TB, db *gorm.DB, table Table, ddl string) {
	t.Helper()

	var existing []string
	err := db.Raw(
		"SELECT COLUMN_NAME FROM information_schema.COLUMNS"+
			" WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?",
		string(table),
	).Scan(&existing).Error
	if err != nil {
		t.Fatalf("%sの列の取得に失敗しました: %v", table, err)
	}

	var missing []string
	for _, m := range columnDefinition.FindAllStringSubmatch(ddl, -1) {
		if !slices.Contains(existing, m[1]) {
			missing = append(missing, m[1])
		}
	}
	if len(missing) > 0 {
		t.Fatalf("%sに列%sがありません。以前のテスト用ヘルパーが作った古い定義のテーブルが残っているおそれがあります。"+
			"テスト用DBのテーブルを作り直してください", table, strings.Join(missing, "・"))
	}
}

// tableOptions は、Railsのスキーマと同じ文字コード・照合順序です。
const tableOptions = " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci"

// 各テーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const (
	prefecturesDDL = "CREATE TABLE IF NOT EXISTS `prefectures` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` varchar(255) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_prefectures_on_name` (`name`)" +
		")" + tableOptions
	addressesDDL = "CREATE TABLE IF NOT EXISTS `addresses` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`postal_code` varchar(8) NOT NULL," +
		"`city` varchar(50) NOT NULL," +
		"`town` varchar(50) DEFAULT NULL," +
		"`street_address` varchar(100) DEFAULT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`prefecture_id` bigint DEFAULT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_addresses_on_prefecture_id` (`prefecture_id`)," +
		"CONSTRAINT `fk_rails_4d8c0c2714` FOREIGN KEY (`prefecture_id`)" +
		" REFERENCES `prefectures` (`id`)" +
		")" + tableOptions
	highSchoolsDDL = "CREATE TABLE IF NOT EXISTS `high_schools` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` varchar(50) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`prefecture_id` bigint NOT NULL," +
		"`school_code` varchar(255) DEFAULT NULL," +
		"`csv_managed` tinyint(1) NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_high_schools_on_name_and_prefecture_id` (`name`,`prefecture_id`)," +
		"KEY `index_high_schools_on_prefecture_id` (`prefecture_id`)," +
		"UNIQUE KEY `index_high_schools_on_school_code` (`school_code`)," +
		"CONSTRAINT `fk_rails_be3f977d45` FOREIGN KEY (`prefecture_id`)" +
		" REFERENCES `prefectures` (`id`)" +
		")" + tableOptions
	gradesDDL = "CREATE TABLE IF NOT EXISTS `grades` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`high_school_id` bigint NOT NULL," +
		"`year` int NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_grades_on_high_school_id_and_year` (`high_school_id`,`year`)," +
		"KEY `index_grades_on_high_school_id` (`high_school_id`)," +
		"CONSTRAINT `fk_rails_7385bee23b` FOREIGN KEY (`high_school_id`)" +
		" REFERENCES `high_schools` (`id`)" +
		")" + tableOptions
	userPersonalInfosDDL = "CREATE TABLE IF NOT EXISTS `user_personal_infos` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`phone_number` varchar(255) DEFAULT NULL," +
		"`birthday` date DEFAULT NULL," +
		"`gender` int DEFAULT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_user_personal_infos_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_b351ba5654` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
	teacherPermissionsDDL = "CREATE TABLE IF NOT EXISTS `teacher_permissions` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`user_id` bigint NOT NULL," +
		"`grade_scope` int DEFAULT NULL," +
		"`manage_other_teachers` tinyint(1) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`lock_version` int NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_teacher_permissions_on_user_id` (`user_id`)," +
		"CONSTRAINT `fk_rails_c00eefec4a` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)" +
		")" + tableOptions
)

// definition は、table の CREATE TABLE 文と、外部キーの参照先のテーブルを返します。
//
// 引数:
//   - t: 実行中のテスト
//   - table: テーブル
//
// 戻り値:
//   - string: CREATE TABLE 文
//   - []Table: 参照先のテーブル
func definition(t testing.TB, table Table) (string, []Table) {
	t.Helper()

	switch table {
	case Prefectures:
		return prefecturesDDL, nil
	case Addresses:
		return addressesDDL, []Table{Prefectures}
	case HighSchools:
		return highSchoolsDDL, []Table{Prefectures}
	case Grades:
		return gradesDDL, []Table{HighSchools}
	case SchoolClasses:
		return schoolClassesDDL, []Table{Grades}
	case UserRoles:
		return userRolesDDL, nil
	case Users:
		return usersDDL, []Table{Addresses, Grades, HighSchools, SchoolClasses, UserRoles}
	case UserPersonalInfos:
		return userPersonalInfosDDL, []Table{Users}
	case TeacherPermissions:
		return teacherPermissionsDDL, []Table{Users}
	case Subjects, Courses, Units, Questions, QuestionChoices, QuestionHints, QuestionExplanations:
		return curriculumDefinition(table)
	case Goals:
		return goalsDDL, []Table{Users}
	case Tasks:
		return tasksDDL, []Table{Users, Goals}
	case TaskUnits:
		return taskUnitsDDL, []Table{Units, Tasks}
	case QuestionHistories:
		return questionHistoriesDDL, []Table{Users, Courses, Units, Questions, QuestionChoices, Tasks}
	case DraftTasks:
		return draftTasksDDL, []Table{Users, Goals}
	case DraftTaskUnits:
		return draftTaskUnitsDDL, []Table{DraftTasks, Units}
	case StudyLogs:
		return studyLogsDDL, []Table{Users, Tasks, Units}
	case UserOverallQuestionStats, Reflections, UserSubjectQuestionStats,
		UserUnitQuestionStats, TeacherGrades, TeacherSchoolClasses, ImportHistories,
		Announcements, TeacherNotifications, SchoolClassRequests,
		InterviewRequests, AnnouncementTargets:
		return usageDataDefinition(table)
	case AccountLinkAudits:
		return accountLinkAuditsDDL, []Table{Users}
	default:
		t.Fatalf("テーブル%sの定義がありません", table)

		return "", nil
	}
}

// Begin は、トランザクションを開始して返します。
//
// 概要:
// テストの終了時にロールバックします。
//
// 引数:
//   - t: 実行中のテスト
//   - db: DB接続
//
// 戻り値:
//   - *gorm.DB: トランザクション
func Begin(t testing.TB, db *gorm.DB) *gorm.DB {
	t.Helper()

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("トランザクションの開始に失敗しました: %v", tx.Error)
	}
	t.Cleanup(func() {
		if err := tx.Rollback().Error; err != nil {
			t.Errorf("トランザクションのロールバックに失敗しました: %v", err)
		}
	})

	return tx
}

// Insert は、table に1行を挿入し、採番された id を返します。
//
// 概要:
// values に created_at・updated_at が無ければ現在時刻（UTC）を補います。失敗したら t.Fatalf します。
// tx には Begin 等で開始したトランザクションを渡します。
// 採番値を SELECT LAST_INSERT_ID() で取るため、接続プール（トランザクションでない *gorm.DB）を渡すと、
// 別の接続の値を読むおそれがあります。
// 渡されたのがトランザクションでない場合は、挿入せずに t.Fatalf します。
// 列名・テーブル名は検証せずに SQL へ連結するため、テストのリテラルだけを渡します。
//
// 引数:
//   - t: 実行中のテスト
//   - tx: トランザクション
//   - table: 挿入先のテーブル
//   - values: 列名と値
//
// 戻り値:
//   - uint: 採番された id
func Insert(t testing.TB, tx *gorm.DB, table Table, values map[string]any) uint {
	t.Helper()

	if _, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok {
		t.Fatalf("%sへの挿入には、testdb.Begin 等で開始したトランザクションを渡してください", table)
	}

	now := time.Now().UTC()
	row := make(map[string]any, len(values)+2)
	row["created_at"] = now
	row["updated_at"] = now
	for column, value := range values {
		row[column] = value
	}

	columns := make([]string, 0, len(row))
	for column := range row {
		columns = append(columns, column)
	}
	slices.Sort(columns)

	quoted := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	for _, column := range columns {
		quoted = append(quoted, "`"+column+"`")
		args = append(args, row[column])
	}

	query := "INSERT INTO `" + string(table) + "` (" + strings.Join(quoted, ",") + ") VALUES (" +
		strings.TrimSuffix(strings.Repeat("?,", len(columns)), ",") + ")"
	if err := tx.Exec(query, args...).Error; err != nil {
		t.Fatalf("%sへの挿入に失敗しました: %v", table, err)
	}

	var id uint
	if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
		t.Fatalf("%sの採番されたidの取得に失敗しました: %v", table, err)
	}

	return id
}

// Unique は、呼ぶたびに異なる8文字の16進文字列を返します。
//
// 概要:
// 一意制約のある列の値の接尾辞に使います。
//
// 引数:
//   - t: 実行中のテスト
//
// 戻り値:
//   - string: 16進文字列
func Unique(t testing.TB) string {
	t.Helper()

	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("乱数の生成に失敗しました: %v", err)
	}

	return hex.EncodeToString(b)
}
