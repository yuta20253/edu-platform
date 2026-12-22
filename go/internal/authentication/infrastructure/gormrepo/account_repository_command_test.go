package gormrepo_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var uuidV4 = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

func createParams(t *testing.T, r refs) repository.CreateAccountParams {
	t.Helper()

	return repository.CreateAccountParams{
		Email:        mustEmail(t, "new"+testdb.Unique(t)+"@example.com"),
		PasswordHash: "hash-new", UserRoleID: r.roles[2],
		HighSchoolID: &r.highSchool, GradeID: &r.grade, Name: "山田太郎", NameKana: "ヤマダタロウ",
	}
}

func TestAccountRepository_Create(t *testing.T) {
	t.Run("全フィールドが反映されactivated_atは未設定", testCreateReflectsAllFields)
	t.Run("jtiが生成され作成ごとに異なる", testCreateGeneratesJTI)
	t.Run("メールアドレスの重複はErrEmailAlreadyTaken", testCreateDuplicateEmail)
	t.Run("メール以外の一意制約違反はErrEmailAlreadyTakenにならない", testCreateDuplicateJTI)
}

// 全フィールドが反映されactivated_atは未設定
func testCreateReflectsAllFields(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	params := createParams(t, r)

	got, err := gormrepo.NewAccountRepository(db).Create(ctx, params)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	row := reload(t, db, got.ID)
	if row.Email != params.Email.String() || row.EncryptedPassword != "hash-new" ||
		row.UserRoleID == nil || *row.UserRoleID != r.roles[2] ||
		row.HighSchoolID == nil || *row.HighSchoolID != r.highSchool ||
		row.GradeID == nil || *row.GradeID != r.grade ||
		row.Name == nil || *row.Name != "山田太郎" ||
		row.NameKana == nil || *row.NameKana != "ヤマダタロウ" ||
		row.ActivatedAt != nil || row.PasswordResetRequired || row.DeletedAt != nil {
		t.Errorf("row = %+v", row)
	}
	if got.ID == 0 || got.Email != params.Email || got.JTI != row.JTI || got.ActivatedAt != nil {
		t.Errorf("Create() = %+v, want 保存した行と同じ内容", got)
	}
}

// jtiが生成され作成ごとに異なる
func testCreateGeneratesJTI(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	repo := gormrepo.NewAccountRepository(db)

	first, err1 := repo.Create(ctx, createParams(t, r))
	second, err2 := repo.Create(ctx, createParams(t, r))
	if err1 != nil || err2 != nil {
		t.Fatalf("Create() errors = %v, %v", err1, err2)
	}

	if !uuidV4.MatchString(first.JTI) || !uuidV4.MatchString(second.JTI) {
		t.Errorf("jti = %q, %q, want UUID v4の形式", first.JTI, second.JTI)
	}
	if first.JTI == second.JTI {
		t.Errorf("jti = %q が2回の作成で同じです", first.JTI)
	}
}

// メールアドレスの重複はErrEmailAlreadyTaken
func testCreateDuplicateEmail(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	repo := gormrepo.NewAccountRepository(db)
	params := createParams(t, r)
	if _, err := repo.Create(ctx, params); err != nil {
		t.Fatalf("1回目のCreate() error = %v", err)
	}

	_, err := repo.Create(ctx, params)
	if !errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
		t.Errorf("Create() error = %v, want ErrEmailAlreadyTaken", err)
	}
}

// メール以外の一意制約違反はErrEmailAlreadyTakenにならない
func testCreateDuplicateJTI(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	existing := insertUser(t, db, r, map[string]any{"jti": "fixed-jti-" + testdb.Unique(t)})
	takenJTI := reload(t, db, existing).JTI

	// 作成する行のjtiを既存の行と同じにして、jtiの一意制約に違反させる
	err := db.Callback().Create().Before("gorm:create").Register("test:fix_jti",
		func(tx *gorm.DB) {
			if m, ok := tx.Statement.Dest.(*gormrepo.UserModel); ok {
				m.JTI = takenJTI
			}
		})
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	_, createErr := gormrepo.NewAccountRepository(db).Create(ctx, createParams(t, r))
	if createErr == nil {
		t.Fatal("Create() error = nil, want jtiの一意制約違反")
	}
	if !strings.Contains(createErr.Error(), "index_users_on_jti") {
		t.Fatalf("Create() error = %v, want jtiの一意制約違反", createErr)
	}
	if errors.Is(createErr, domainerrors.ErrEmailAlreadyTaken) {
		t.Errorf("Create() error = %v, want ErrEmailAlreadyTakenでないこと", createErr)
	}
}

func TestAccountRepository_ActivateProvisionalAccount(t *testing.T) {
	t.Run("各項目が更新される", func(t *testing.T) {
		db, r := setup(t)
		id := insertUser(t, db, r, map[string]any{
			"password_reset_required": true, "name": "仮", "name_kana": "カリ",
		})
		activatedAt := time.Now().UTC().Truncate(time.Microsecond)
		email := "activated" + testdb.Unique(t) + "@example.com"

		err := gormrepo.NewAccountRepository(db).ActivateProvisionalAccount(
			context.Background(), id, repository.ActivateAccountParams{
				Email: mustEmail(t, email), PasswordHash: "hash-2",
				Name: "山田", NameKana: "ヤマダ", ActivatedAt: activatedAt,
			})
		if err != nil {
			t.Fatalf("ActivateProvisionalAccount() error = %v", err)
		}

		row := reload(t, db, id)
		if row.Email != email || row.EncryptedPassword != "hash-2" ||
			row.Name == nil || *row.Name != "山田" || row.NameKana == nil || *row.NameKana != "ヤマダ" ||
			row.PasswordResetRequired || row.ActivatedAt == nil || !row.ActivatedAt.Equal(activatedAt) {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("メールアドレスの重複はErrEmailAlreadyTaken", func(t *testing.T) {
		db, r := setup(t)
		other := insertUser(t, db, r, nil)
		id := insertUser(t, db, r, map[string]any{"password_reset_required": true})

		err := gormrepo.NewAccountRepository(db).ActivateProvisionalAccount(
			context.Background(), id, repository.ActivateAccountParams{
				Email: mustEmail(t, reload(t, db, other).Email), PasswordHash: "hash-2",
				Name: "山田", NameKana: "ヤマダ", ActivatedAt: time.Now().UTC(),
			})
		if !errors.Is(err, domainerrors.ErrEmailAlreadyTaken) {
			t.Errorf("ActivateProvisionalAccount() error = %v, want ErrEmailAlreadyTaken", err)
		}
	})
}

// 有効化済みの行は更新されず、ErrProvisionalAccountAlreadyActivated になる
func TestAccountRepository_ActivateProvisionalAccount_AlreadyActivated(t *testing.T) {
	db, r := setup(t)
	first := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	id := insertUser(t, db, r, map[string]any{
		"encrypted_password": "first-hash", "name": "先", "name_kana": "サキ", "activated_at": first,
	})

	err := gormrepo.NewAccountRepository(db).ActivateProvisionalAccount(
		context.Background(), id, repository.ActivateAccountParams{
			Email: mustEmail(t, "late"+testdb.Unique(t)+"@example.com"), PasswordHash: "late-hash",
			Name: "後", NameKana: "アト", ActivatedAt: time.Now().UTC(),
		})
	if !errors.Is(err, domainerrors.ErrProvisionalAccountAlreadyActivated) {
		t.Fatalf("ActivateProvisionalAccount() error = %v, want 有効化済みのエラー", err)
	}

	row := reload(t, db, id)
	if row.EncryptedPassword != "first-hash" || row.Name == nil || *row.Name != "先" ||
		row.ActivatedAt == nil || !row.ActivatedAt.Equal(first) {
		t.Errorf("row = %+v, want 先に有効化した内容のまま", row)
	}
}

// 招待を完了した（パスワードを設定した）アカウントは更新されず、ErrProvisionalAccountAlreadyActivated になる
func TestAccountRepository_ActivateProvisionalAccount_InvitationCompleted(t *testing.T) {
	db, r := setup(t)
	id := insertUser(t, db, r, map[string]any{
		"encrypted_password": "set-hash", "name": "設定済み", "name_kana": "セッテイズミ",
		"password_reset_required": false,
	})
	before := reload(t, db, id)

	err := gormrepo.NewAccountRepository(db).ActivateProvisionalAccount(
		context.Background(), id, repository.ActivateAccountParams{
			Email: mustEmail(t, "late"+testdb.Unique(t)+"@example.com"), PasswordHash: "late-hash",
			Name: "後", NameKana: "アト", ActivatedAt: time.Now().UTC(),
		})
	if !errors.Is(err, domainerrors.ErrProvisionalAccountAlreadyActivated) {
		t.Fatalf("ActivateProvisionalAccount() error = %v, want 有効化済みのエラー", err)
	}

	row := reload(t, db, id)
	if row.Email != before.Email || row.EncryptedPassword != "set-hash" || row.ActivatedAt != nil ||
		row.Name == nil || *row.Name != "設定済み" {
		t.Errorf("row = %+v, want 変更前 %+v のまま", row, before)
	}
}

// 有効化すると、発行済みのリセットトークンは使えなくなる
func TestActivateProvisionalAccount(t *testing.T) {
	db, r := setup(t)
	id := insertAccountWithToken(t, db, r, "digest-"+testdb.Unique(t))

	err := gormrepo.NewAccountRepository(db).ActivateProvisionalAccount(
		context.Background(), id, repository.ActivateAccountParams{
			Email: mustEmail(t, "activated"+testdb.Unique(t)+"@example.com"), PasswordHash: "hash-2",
			Name: "山田", NameKana: "ヤマダ", ActivatedAt: time.Now().UTC(),
		})
	if err != nil {
		t.Fatalf("ActivateProvisionalAccount() error = %v", err)
	}

	row := reload(t, db, id)
	if row.ResetPasswordToken != nil || row.ResetPasswordSentAt != nil {
		t.Errorf("row = %+v, want リセットトークンと発行日時がNULL", row)
	}
}

func TestAccountRepository_UpdateJTI(t *testing.T) {
	t.Run("jtiが更新される", func(t *testing.T) {
		db, r := setup(t)
		id := insertUser(t, db, r, nil)
		before := reload(t, db, id)
		newJTI := "new-jti-" + testdb.Unique(t)

		repo := gormrepo.NewAccountRepository(db)
		if err := repo.UpdateJTI(context.Background(), id, newJTI); err != nil {
			t.Fatalf("UpdateJTI() error = %v", err)
		}

		row := reload(t, db, id)
		if row.JTI != newJTI || row.Email != before.Email ||
			row.EncryptedPassword != before.EncryptedPassword {
			t.Errorf("row = %+v, want jtiだけが%qへ変わる（変更前 %+v）", row, newJTI, before)
		}
	})
}

func TestAccountRepository_SaveResetToken(t *testing.T) {
	t.Run("ダイジェストと発行日時が保存される", func(t *testing.T) {
		db, r := setup(t)
		id := insertUser(t, db, r, nil)
		issuedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
		digest := "digest-" + testdb.Unique(t)

		repo := gormrepo.NewAccountRepository(db)
		err := repo.SaveResetToken(context.Background(), id, digest, issuedAt)
		if err != nil {
			t.Fatalf("SaveResetToken() error = %v", err)
		}

		row := reload(t, db, id)
		if row.ResetPasswordToken == nil || *row.ResetPasswordToken != digest ||
			row.ResetPasswordSentAt == nil || !row.ResetPasswordSentAt.Equal(issuedAt) {
			t.Errorf("row = %+v", row)
		}
	})
}

// insertAccountWithToken は、リセットトークンを発行済みの招待待ちのアカウントを作ります。
func insertAccountWithToken(t *testing.T, db *gorm.DB, r refs, digest string) uint {
	t.Helper()

	return insertUser(t, db, r, map[string]any{
		"password_reset_required": true, "reset_password_token": digest,
		"reset_password_sent_at": time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond),
	})
}

func TestAccountRepository_UpdatePasswordAndConsumeResetToken(t *testing.T) {
	t.Run("パスワード更新とトークン消費が同時に反映される", testConsumeUpdatesPasswordAndToken)
	t.Run("ダイジェスト不一致は何も更新せずconsumedが偽", testConsumeDigestMismatch)
	t.Run("同じダイジェストの2回目はconsumedが偽", testConsumeSecondCall)
	t.Run("passwordResetRequiredが反映される", testConsumePasswordResetRequired)
}

// パスワード更新とトークン消費が同時に反映される
func testConsumeUpdatesPasswordAndToken(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	digest := "digest-" + testdb.Unique(t)
	id := insertAccountWithToken(t, db, r, digest)

	consumed, err := gormrepo.NewAccountRepository(db).
		UpdatePasswordAndConsumeResetToken(ctx, id, digest, "hash-new", false)
	if err != nil || !consumed {
		t.Fatalf("UpdatePasswordAndConsumeResetToken() = %v, %v, want true, nil", consumed, err)
	}

	row := reload(t, db, id)
	if row.EncryptedPassword != "hash-new" || row.ResetPasswordToken != nil ||
		row.ResetPasswordSentAt != nil {
		t.Errorf("row = %+v, want パスワード更新とトークンのクリア", row)
	}
}

// ダイジェスト不一致は何も更新せずconsumedが偽
func testConsumeDigestMismatch(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	digest := "digest-" + testdb.Unique(t)
	id := insertAccountWithToken(t, db, r, digest)
	before := reload(t, db, id)

	consumed, err := gormrepo.NewAccountRepository(db).
		UpdatePasswordAndConsumeResetToken(ctx, id, digest+"x", "hash-new", false)
	if err != nil || consumed {
		t.Fatalf("UpdatePasswordAndConsumeResetToken() = %v, %v, want false, nil", consumed, err)
	}

	row := reload(t, db, id)
	if row.EncryptedPassword != before.EncryptedPassword || !row.PasswordResetRequired ||
		row.ResetPasswordToken == nil || *row.ResetPasswordToken != digest ||
		row.ResetPasswordSentAt == nil {
		t.Errorf("row = %+v, want 変更前 %+v のまま", row, before)
	}
}

// 同じダイジェストの2回目はconsumedが偽
func testConsumeSecondCall(t *testing.T) {
	ctx := context.Background()
	db, r := setup(t)
	repo := gormrepo.NewAccountRepository(db)
	digest := "digest-" + testdb.Unique(t)
	id := insertAccountWithToken(t, db, r, digest)

	first, err1 := repo.UpdatePasswordAndConsumeResetToken(ctx, id, digest, "hash-1", false)
	second, err2 := repo.UpdatePasswordAndConsumeResetToken(ctx, id, digest, "hash-2", false)
	if err1 != nil || err2 != nil || !first || second {
		t.Fatalf("結果 = (%v, %v), (%v, %v), want (true, nil), (false, nil)", first, err1, second, err2)
	}

	if row := reload(t, db, id); row.EncryptedPassword != "hash-1" {
		t.Errorf("encrypted_password = %q, want 1回目の hash-1 のまま", row.EncryptedPassword)
	}
}

// passwordResetRequiredが反映される
func testConsumePasswordResetRequired(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		required bool
	}{
		{name: "偽を渡すと偽へ更新される", required: false},
		{name: "真を渡すと真のまま維持される", required: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, r := setup(t)
			digest := "digest-" + testdb.Unique(t)
			id := insertAccountWithToken(t, db, r, digest)

			consumed, err := gormrepo.NewAccountRepository(db).
				UpdatePasswordAndConsumeResetToken(ctx, id, digest, "hash-new", tt.required)
			if err != nil || !consumed {
				t.Fatalf("UpdatePasswordAndConsumeResetToken() = %v, %v, want true, nil", consumed, err)
			}

			if row := reload(t, db, id); row.PasswordResetRequired != tt.required {
				t.Errorf("password_reset_required = %v, want %v", row.PasswordResetRequired, tt.required)
			}
		})
	}
}
