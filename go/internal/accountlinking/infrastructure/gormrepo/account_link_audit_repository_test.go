package gormrepo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// fixture は、テストで用意した参照先の行のIDと接続です。
type fixture struct {
	db          *gorm.DB // トランザクションではない接続
	tx          *gorm.DB // テストの終了時にロールバックするトランザクション
	role        uint
	highSchool  uint
	grade       uint
	schoolClass uint
}

// setup は、users と参照先と tables を用意します。
func setup(t *testing.T, tables ...testdb.Table) fixture {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, append([]testdb.Table{testdb.Users}, tables...)...)

	f := fixture{db: db, tx: testdb.Begin(t, db)}
	f.role = findOrInsertStudentRole(t, f.tx)

	suffix := testdb.Unique(t)
	prefecture := testdb.Insert(t, f.tx, testdb.Prefectures, map[string]any{"name": "県" + suffix})
	f.highSchool = testdb.Insert(t, f.tx, testdb.HighSchools, map[string]any{
		"name": "高校" + suffix, "prefecture_id": prefecture,
	})
	f.grade = testdb.Insert(t, f.tx, testdb.Grades, map[string]any{
		"high_school_id": f.highSchool, "year": 1,
	})
	f.schoolClass = testdb.Insert(t, f.tx, testdb.SchoolClasses, map[string]any{
		"grade_id": f.grade, "name": "1組",
	})

	return f
}

// findOrInsertStudentRole は、user_roles.name が一意なため、既にある行は作り直さずそのIDを返します。
func findOrInsertStudentRole(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	const student = 1
	var ids []uint
	err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", student).Scan(&ids).Error
	if err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}
	if len(ids) > 0 {
		return ids[0]
	}

	return testdb.Insert(t, tx, testdb.UserRoles, map[string]any{"name": student})
}

// insertUser は users に1行を作り、そのIDを返します。
// values で指定しない必須の列は、一意な値で補います。
func (f fixture) insertUser(t *testing.T, values map[string]any) uint {
	t.Helper()

	suffix := testdb.Unique(t)
	row := map[string]any{
		"email":              "user" + suffix + "@example.com",
		"encrypted_password": "hash",
		"jti":                "jti-" + suffix,
		"user_role_id":       f.role,
	}
	for column, value := range values {
		row[column] = value
	}

	return testdb.Insert(t, f.tx, testdb.Users, row)
}

func mustStudentNumber(t *testing.T, raw string) valueobject.StudentNumber {
	t.Helper()

	got, err := valueobject.NewStudentNumber(raw)
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	return got
}

type auditRow struct {
	UserID        uint
	MergedUserID  uint
	StudentNumber string
	HighSchoolID  uint
	GradeID       uint
	SchoolClassID *uint
	Result        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func auditRows(t *testing.T, tx *gorm.DB, userID uint) []auditRow {
	t.Helper()

	var rows []auditRow
	err := tx.Table("account_link_audits").Where("user_id = ?", userID).Scan(&rows).Error
	if err != nil {
		t.Fatalf("監査ログの取得に失敗しました: %v", err)
	}

	return rows
}

func newAudit(
	t *testing.T, f fixture, userID uint, modify func(p *entity.AccountLinkAuditParams),
) *entity.AccountLinkAudit {
	t.Helper()

	params := entity.AccountLinkAuditParams{
		UserID:        userID,
		MergedUserID:  userID + 1,
		StudentNumber: mustStudentNumber(t, "ABC-123"),
		HighSchoolID:  f.highSchool,
		GradeID:       f.grade,
		SchoolClassID: &f.schoolClass,
		Result:        valueobject.NewAccountLinkResultSuccess(),
		CreatedAt:     time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	if modify != nil {
		modify(&params)
	}
	audit, err := entity.NewAccountLinkAudit(params)
	if err != nil {
		t.Fatalf("NewAccountLinkAudit() error = %v", err)
	}

	return audit
}

func TestAccountLinkAuditRepository_Save(t *testing.T) {
	f := setup(t, testdb.AccountLinkAudits)
	repo := gormrepo.NewAccountLinkAuditRepository(f.tx)
	ctx := context.Background()

	t.Run("学籍情報を含む1行を保存する", func(t *testing.T) {
		userID := f.insertUser(t, nil)
		audit := newAudit(t, f, userID, nil)

		if err := repo.Save(ctx, audit); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		rows := auditRows(t, f.tx, userID)
		if len(rows) != 1 {
			t.Fatalf("行数 = %d, want 1", len(rows))
		}
		got := rows[0]
		if got.MergedUserID != userID+1 || got.StudentNumber != "ABC-123" ||
			got.HighSchoolID != f.highSchool || got.GradeID != f.grade ||
			got.SchoolClassID == nil || *got.SchoolClassID != f.schoolClass ||
			got.Result != "success" || !got.CreatedAt.Equal(audit.CreatedAt()) || got.UpdatedAt.IsZero() {
			t.Errorf("保存した行 = %+v", got)
		}
	})

	t.Run("クラスなしの失敗を保存する", func(t *testing.T) {
		userID := f.insertUser(t, nil)
		audit := newAudit(t, f, userID, func(p *entity.AccountLinkAuditParams) {
			p.SchoolClassID = nil
			p.Result = valueobject.NewAccountLinkResultFailed()
		})

		if err := repo.Save(ctx, audit); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		rows := auditRows(t, f.tx, userID)
		if len(rows) != 1 || rows[0].SchoolClassID != nil || rows[0].Result != "failed" {
			t.Errorf("保存した行 = %+v", rows)
		}
	})

}

func TestAccountLinkAuditRepository_Save_失敗とトランザクション(t *testing.T) {
	f := setup(t, testdb.AccountLinkAudits)
	repo := gormrepo.NewAccountLinkAuditRepository(f.tx)
	ctx := context.Background()

	t.Run("ctxのトランザクションに参加する", func(t *testing.T) {
		userID := f.insertUser(t, nil)
		// 未コミットの利用者は、同じトランザクションからでなければ参照できない
		outer := gormrepo.NewAccountLinkAuditRepository(f.db)
		rollback := errors.New("rollback")

		err := gormtx.NewTransactionManager(f.tx).WithinTransaction(ctx, func(ctx context.Context) error {
			if err := outer.Save(ctx, newAudit(t, f, userID, nil)); err != nil {
				return err
			}

			return rollback
		})

		if !errors.Is(err, rollback) {
			t.Fatalf("error = %v, want rollback", err)
		}
		if rows := auditRows(t, f.tx, userID); len(rows) != 0 {
			t.Errorf("ロールバック後の行数 = %d, want 0", len(rows))
		}
	})

	t.Run("保存に失敗したらエラー", func(t *testing.T) {
		missingUserID := f.insertUser(t, nil) + 1000

		if err := repo.Save(ctx, newAudit(t, f, missingUserID, nil)); err == nil {
			t.Error("error = nil, want error")
		}
	})
}
