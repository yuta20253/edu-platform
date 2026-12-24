package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var oldTime = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

func TestProfileAccountStore_FindByUserID(t *testing.T) {
	tx := mustBegin(t)
	gradeID := insertGrade(t, tx, 1)
	classID := insertSchoolClass(t, tx, gradeID)
	var highSchoolID uint
	if err := tx.Raw("SELECT high_school_id FROM grades WHERE id = ?", gradeID).
		Scan(&highSchoolID).Error; err != nil {
		t.Fatalf("学年の高校の取得に失敗しました: %v", err)
	}
	userID := insertUser(t, tx, map[string]any{
		"name": "氏名", "name_kana": "シメイ", "high_school_id": highSchoolID,
		"grade_id": gradeID, "school_class_id": classID,
	})
	store := application.NewProfileAccountStore(tx)

	t.Run("高校が取得できる", func(t *testing.T) {
		got, err := store.FindByUserID(context.Background(), userID)
		if err != nil {
			t.Fatalf("FindByUserID() error = %v", err)
		}
		if got.HighSchoolID == nil || *got.HighSchoolID != highSchoolID {
			t.Errorf("HighSchoolID = %v, want %d", got.HighSchoolID, highSchoolID)
		}
	})

	t.Run("氏名・氏名カナ・住所・学年・学級が取得できる", func(t *testing.T) {
		got, err := store.FindByUserID(context.Background(), userID)
		if err != nil {
			t.Fatalf("FindByUserID() error = %v", err)
		}
		if got.UserID != userID || got.Name != "氏名" || got.NameKana != "シメイ" || got.AddressID != nil {
			t.Errorf("FindByUserID() = %+v", got)
		}
		if got.GradeID == nil || *got.GradeID != gradeID ||
			got.SchoolClassID == nil || *got.SchoolClassID != classID {
			t.Errorf("GradeID = %v, SchoolClassID = %v, want %d, %d",
				got.GradeID, got.SchoolClassID, gradeID, classID)
		}
	})

	t.Run("存在しないユーザーはErrRecordNotFoundを含むエラー", func(t *testing.T) {
		_, err := store.FindByUserID(context.Background(), userID+100000)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("FindByUserID() error = %v, want gorm.ErrRecordNotFound を含む", err)
		}
	})
}

func TestProfileAccountStore_SchoolClassGradeID(t *testing.T) {
	tx := mustBegin(t)
	gradeID := insertGrade(t, tx, 2)
	classID := insertSchoolClass(t, tx, gradeID)
	store := application.NewProfileAccountStore(tx)

	t.Run("存在する学級でgrade_idが返る", func(t *testing.T) {
		got, err := store.SchoolClassGradeID(context.Background(), classID)
		if err != nil || got == nil || *got != gradeID {
			t.Errorf("SchoolClassGradeID() = (%v, %v), want (%d, nil)", got, err, gradeID)
		}
	})

	t.Run("存在しない学級で(nil, nil)", func(t *testing.T) {
		got, err := store.SchoolClassGradeID(context.Background(), classID+100000)
		if err != nil || got != nil {
			t.Errorf("SchoolClassGradeID() = (%v, %v), want (nil, nil)", got, err)
		}
	})
}

func TestProfileAccountStore_Update_ZeroValuesReplace(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	userID := insertUser(t, tx, map[string]any{"address_id": addressID})

	err := application.NewProfileAccountStore(tx).Update(context.Background(),
		&application.ProfileAccount{UserID: userID, Name: "", NameKana: "", AddressID: nil})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got := mustUserRow(t, tx, userID)
	if got.Name != "" || got.NameKana != "" || got.AddressID != nil {
		t.Errorf("Update後 = %+v, want name・name_kanaが空文字、address_idがNULL", got)
	}
}

func TestProfileAccountStore_Update_DoesNotTouchOtherColumns(t *testing.T) {
	tx := mustBegin(t)
	gradeID := insertGrade(t, tx, 1)
	userID := insertUser(t, tx, map[string]any{
		"email": "keep@example.com", "jti": "keep" + testdb.Unique(t),
	})
	other := insertUser(t, tx, map[string]any{"name": "他人"})
	before := mustUserRow(t, tx, userID)

	// 読み取り専用の列に値があっても書き込まない
	account := &application.ProfileAccount{
		UserID: userID, Name: "新", NameKana: "シン", GradeID: &gradeID,
	}
	err := application.NewProfileAccountStore(tx).Update(context.Background(), account)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got := mustUserRow(t, tx, userID)
	if got.Email != before.Email || got.Jti != before.Jti {
		t.Errorf("email・jti = %q・%q, want %q・%q", got.Email, got.Jti, before.Email, before.Jti)
	}
	var stored *uint
	err = tx.Raw("SELECT grade_id FROM users WHERE id = ?", userID).Scan(&stored).Error
	if err != nil {
		t.Fatalf("grade_idの取得に失敗しました: %v", err)
	}
	if stored != nil {
		t.Errorf("grade_id = %v, want NULL（読み取り専用の列は書き込まない）", *stored)
	}
	if o := mustUserRow(t, tx, other); o.Name != "他人" {
		t.Errorf("他のユーザーの name = %q, want %q", o.Name, "他人")
	}
}

func TestProfileAccountStore_Update_UpdatesUpdatedAt(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, map[string]any{"updated_at": oldTime})

	err := application.NewProfileAccountStore(tx).Update(context.Background(),
		&application.ProfileAccount{UserID: userID, Name: "新", NameKana: "シン"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got := mustUserRow(t, tx, userID).UpdatedAt; !got.After(oldTime.Add(24 * time.Hour)) {
		t.Errorf("updated_at = %v, want 更新時刻（%vより後）", got, oldTime)
	}
}

func TestPersonalInfoStore_FindByUserID_NotFound(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)

	got, err := application.NewPersonalInfoStore(tx).FindByUserID(context.Background(), userID)
	if err != nil || got != nil {
		t.Errorf("FindByUserID() = (%v, %v), want (nil, nil)", got, err)
	}
}

func TestPersonalInfoStore_FindByUserID_IgnoresDeletedAt(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	id := insertPersonalInfo(t, tx, userID, map[string]any{
		"gender": 1, "deleted_at": time.Now().UTC(),
	})

	got, err := application.NewPersonalInfoStore(tx).FindByUserID(context.Background(), userID)
	if err != nil || got == nil || got.ID != id {
		t.Fatalf("FindByUserID() = (%+v, %v), want id = %d の行", got, err, id)
	}
	if got.Gender != application.GenderFemale {
		t.Errorf("Gender = %q, want %q（整数1から戻る）", got.Gender, application.GenderFemale)
	}
}

func TestPersonalInfoStore_FindByUserID_PicksSmallestID(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	first := insertPersonalInfo(t, tx, userID, map[string]any{"gender": 0})
	insertPersonalInfo(t, tx, userID, map[string]any{"gender": 2})
	insertPersonalInfo(t, tx, insertUser(t, tx, nil), map[string]any{"gender": 2})

	got, err := application.NewPersonalInfoStore(tx).FindByUserID(context.Background(), userID)
	if err != nil || got == nil || got.ID != first {
		t.Errorf("FindByUserID() = (%+v, %v), want id = %d の行", got, err, first)
	}
}

func TestPersonalInfoStore_Create(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	birthday := time.Date(2005, 4, 3, 0, 0, 0, 0, time.UTC)
	info := &application.PersonalInfo{
		UserID: userID, PhoneNumber: ptr("09012345678"), Birthday: &birthday,
		Gender: application.GenderOther,
	}

	if err := application.NewPersonalInfoStore(tx).Create(context.Background(), info); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	rows := mustInfoRows(t, tx, userID)
	if len(rows) != 1 || rows[0].ID != info.ID || info.ID == 0 {
		t.Fatalf("行 = %+v, info.ID = %d, want 1行で採番されたid", rows, info.ID)
	}
	got := rows[0]
	if got.PhoneNumber == nil || *got.PhoneNumber != "09012345678" ||
		got.Birthday == nil || got.Birthday.Format("2006-01-02") != "2005-04-03" ||
		got.Gender == nil || *got.Gender != 2 || got.DeletedAt != nil {
		t.Errorf("Create後の行 = %+v", got)
	}
}

func TestPersonalInfoStore_PhoneNumber_NullAndEmpty(t *testing.T) {
	tx := mustBegin(t)
	store := application.NewPersonalInfoStore(tx)

	tests := []struct {
		name  string
		phone *string
	}{
		{name: "nilはNULLで保存される", phone: nil},
		{name: "空文字は空文字で保存される", phone: ptr("")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := insertUser(t, tx, nil)
			info := &application.PersonalInfo{
				UserID: userID, PhoneNumber: tt.phone, Gender: application.GenderMale,
			}
			if err := store.Create(context.Background(), info); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			got := mustInfoRows(t, tx, userID)[0].PhoneNumber
			if (got == nil) != (tt.phone == nil) || (got != nil && *got != *tt.phone) {
				t.Errorf("phone_number = %v, want %v", got, tt.phone)
			}

			read, err := store.FindByUserID(context.Background(), userID)
			if err != nil || read == nil || (read.PhoneNumber == nil) != (tt.phone == nil) {
				t.Errorf("FindByUserID().PhoneNumber = %v (%v), want %v", read, err, tt.phone)
			}
		})
	}
}

func TestPersonalInfoStore_Gender_StoredAsInteger(t *testing.T) {
	tx := mustBegin(t)
	store := application.NewPersonalInfoStore(tx)

	tests := []struct {
		gender application.Gender
		want   int
	}{
		{application.GenderMale, 0},
		{application.GenderFemale, 1},
		{application.GenderOther, 2},
	}

	for _, tt := range tests {
		t.Run(string(tt.gender), func(t *testing.T) {
			userID := insertUser(t, tx, nil)
			if err := store.Create(context.Background(),
				&application.PersonalInfo{UserID: userID, Gender: tt.gender}); err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			if got := mustInfoRows(t, tx, userID)[0].Gender; got == nil || *got != tt.want {
				t.Errorf("gender列 = %v, want %d", got, tt.want)
			}
			read, err := store.FindByUserID(context.Background(), userID)
			if err != nil || read == nil || read.Gender != tt.gender {
				t.Errorf("FindByUserID() = (%+v, %v), want Gender = %q", read, err, tt.gender)
			}
		})
	}

	t.Run("3値以外はエラーで書き込まれない", func(t *testing.T) {
		userID := insertUser(t, tx, nil)
		err := store.Create(context.Background(), &application.PersonalInfo{UserID: userID, Gender: "x"})
		if err == nil {
			t.Error("Create() error = nil, want エラー")
		}
	})
}

func TestPersonalInfoStore_Update_ReplacesAllColumns(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	id := insertPersonalInfo(t, tx, userID, map[string]any{
		"phone_number": "09012345678", "birthday": "2000-01-01", "gender": 1,
	})

	// 電話番号・生年月日が空値でも、全項目が置換される
	err := application.NewPersonalInfoStore(tx).Update(context.Background(),
		&application.PersonalInfo{ID: id, UserID: userID, Gender: application.GenderOther})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	rows := mustInfoRows(t, tx, userID)
	if len(rows) != 1 {
		t.Fatalf("行数 = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.PhoneNumber != nil || row.Birthday != nil || row.Gender == nil || *row.Gender != 2 {
		t.Errorf("Update後の行 = %+v, want phone_number・birthdayがNULL、genderが2", row)
	}
}

func TestPersonalInfoStore_Update_UpdatesUpdatedAt(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	id := insertPersonalInfo(t, tx, userID, map[string]any{"gender": 0, "updated_at": oldTime})

	err := application.NewPersonalInfoStore(tx).Update(context.Background(),
		&application.PersonalInfo{ID: id, UserID: userID, Gender: application.GenderFemale})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got := mustInfoRows(t, tx, userID)[0].UpdatedAt; !got.After(oldTime.Add(24 * time.Hour)) {
		t.Errorf("updated_at = %v, want 更新時刻（%vより後）", got, oldTime)
	}
}

func TestPersonalInfoStore_Update_ScopedByUserID(t *testing.T) {
	tx := mustBegin(t)
	owner := insertUser(t, tx, nil)
	attacker := insertUser(t, tx, nil)
	id := insertPersonalInfo(t, tx, owner, map[string]any{"phone_number": "09012345678", "gender": 0})

	// idが合っていても、user_idが違う行は更新されず、エラーにもならない
	err := application.NewPersonalInfoStore(tx).Update(context.Background(),
		&application.PersonalInfo{ID: id, UserID: attacker, Gender: application.GenderOther})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got := mustInfoRows(t, tx, owner)[0]
	if got.PhoneNumber == nil || *got.PhoneNumber != "09012345678" ||
		got.Gender == nil || *got.Gender != 0 {
		t.Errorf("他ユーザーの行 = %+v, want 変更されない", got)
	}
}

func TestUpdateProfile_Commit(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	userID := insertUser(t, tx, nil)
	birthday := time.Date(2005, 4, 3, 0, 0, 0, 0, time.UTC)

	account := &application.ProfileAccount{
		UserID: userID, Name: "新氏名", NameKana: "シンシメイ", AddressID: &addressID,
	}
	info := &application.PersonalInfo{
		UserID: userID, PhoneNumber: ptr("0312345678"), Birthday: &birthday,
		Gender: application.GenderMale,
	}

	err := application.UpdateProfile(context.Background(), tx, account, info)
	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}

	user := mustUserRow(t, tx, userID)
	if user.Name != "新氏名" || user.NameKana != "シンシメイ" ||
		user.AddressID == nil || *user.AddressID != addressID {
		t.Errorf("usersの行 = %+v", user)
	}
	rows := mustInfoRows(t, tx, userID)
	if len(rows) != 1 || rows[0].PhoneNumber == nil || *rows[0].PhoneNumber != "0312345678" {
		t.Errorf("user_personal_infosの行 = %+v", rows)
	}
}

func TestUpdateProfile_CreatesWhenNoID(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	info := &application.PersonalInfo{UserID: userID, Gender: application.GenderFemale}

	err := application.UpdateProfile(context.Background(), tx,
		&application.ProfileAccount{UserID: userID, Name: "a", NameKana: "ア"}, info)
	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}

	rows := mustInfoRows(t, tx, userID)
	if len(rows) != 1 || info.ID == 0 || rows[0].ID != info.ID {
		t.Errorf("行 = %+v, info.ID = %d, want 1行が新規作成されid が info.ID に入る", rows, info.ID)
	}
}

func TestUpdateProfile_UpdatesExistingRow(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	id := insertPersonalInfo(t, tx, userID, map[string]any{"gender": 0})

	err := application.UpdateProfile(context.Background(), tx,
		&application.ProfileAccount{UserID: userID, Name: "a", NameKana: "ア"},
		&application.PersonalInfo{ID: id, UserID: userID, Gender: application.GenderOther})
	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}

	rows := mustInfoRows(t, tx, userID)
	if len(rows) != 1 || rows[0].ID != id || rows[0].Gender == nil || *rows[0].Gender != 2 {
		t.Errorf("行 = %+v, want id = %d の1行が更新される（行は増えない）", rows, id)
	}
}

func TestUpdateProfile_Rollback(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, map[string]any{"name": "元の氏名"})

	// 存在しないユーザーへの個人情報のINSERTは外部キーで失敗する。先に成功した users の更新も取り消される
	err := application.UpdateProfile(context.Background(), tx,
		&application.ProfileAccount{UserID: userID, Name: "新氏名", NameKana: "シン"},
		&application.PersonalInfo{UserID: userID + 100000, Gender: application.GenderMale})
	if err == nil {
		t.Fatal("UpdateProfile() error = nil, want エラー")
	}

	if got := mustUserRow(t, tx, userID).Name; got != "元の氏名" {
		t.Errorf("name = %q, want %q（Rollbackされる）", got, "元の氏名")
	}
}
