package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/profile/application"
)

// fakeAddressDirectory は、決めた結果を返し、渡された住所IDを記録する偽物です。
type fakeAddressDirectory struct {
	view   application.AddressView
	found  bool
	err    error
	gotIDs []uint
}

func (f *fakeAddressDirectory) ExistsAddress(_ context.Context, _ uint) (bool, error) {
	return f.found, f.err
}

func (f *fakeAddressDirectory) FindAddressByID(
	_ context.Context, id uint,
) (application.AddressView, bool, error) {
	f.gotIDs = append(f.gotIDs, id)

	return f.view, f.found, f.err
}

func findSummary(
	t *testing.T, tx *gorm.DB, dir application.AddressDirectory, userID uint,
) (application.ProfileSummary, error) {
	t.Helper()

	return application.FindProfileSummary(
		context.Background(),
		application.NewProfileAccountStore(tx), application.NewPersonalInfoStore(tx), dir, userID,
	)
}

func TestFindProfileSummary_Assembles(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	userID := insertUser(t, tx, map[string]any{
		"name": "氏名", "name_kana": "シメイ", "address_id": addressID,
	})
	infoID := insertPersonalInfo(t, tx, userID, map[string]any{
		"phone_number": "09012345678", "birthday": "2000-02-03", "gender": 2,
	})
	town := "町"
	view := application.AddressView{ID: addressID, PostalCode: "060-0001", City: "市", Town: &town}
	dir := &fakeAddressDirectory{view: view, found: true}

	got, err := findSummary(t, tx, dir, userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}

	if got.Name != "氏名" || got.NameKana != "シメイ" {
		t.Errorf("Name・NameKana = %q・%q", got.Name, got.NameKana)
	}
	if got.PersonalInfoID == nil || *got.PersonalInfoID != infoID ||
		got.PhoneNumber == nil || *got.PhoneNumber != "09012345678" ||
		got.Birthday == nil || got.Birthday.Format(time.DateOnly) != "2000-02-03" ||
		got.Gender == nil || *got.Gender != "other" {
		t.Errorf("個人情報 = %+v", got)
	}
	if got.Address == nil || *got.Address != view {
		t.Errorf("Address = %+v, want %+v", got.Address, view)
	}
	if len(dir.gotIDs) != 1 || dir.gotIDs[0] != addressID {
		t.Errorf("FindAddressByID に渡した住所ID = %v, want [%d]", dir.gotIDs, addressID)
	}
	if !got.ProfileCompleted {
		t.Error("ProfileCompleted = false, want true")
	}
}

func TestFindProfileSummary_AddressNotFound(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	userID := insertUser(t, tx, map[string]any{"address_id": addressID})
	dir := &fakeAddressDirectory{found: false}

	got, err := findSummary(t, tx, dir, userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}
	if got.Address != nil {
		t.Errorf("Address = %+v, want nil", got.Address)
	}
}

func TestFindProfileSummary_AddressDirectoryFails(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	userID := insertUser(t, tx, map[string]any{"address_id": addressID})
	cause := errors.New("master-data down")

	_, err := findSummary(t, tx, &fakeAddressDirectory{err: cause}, userID)
	if !errors.Is(err, cause) {
		t.Errorf("FindProfileSummary() error = %v, want %v を含む", err, cause)
	}
}

func TestFindProfileSummary_NoAddress(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	dir := &fakeAddressDirectory{found: true, view: application.AddressView{ID: 1}}

	got, err := findSummary(t, tx, dir, userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}
	if got.Address != nil {
		t.Errorf("Address = %+v, want nil", got.Address)
	}
	if len(dir.gotIDs) != 0 {
		t.Errorf("住所IDが無いのに FindAddressByID が呼ばれました: %v", dir.gotIDs)
	}
}

func TestFindProfileSummary_NoPersonalInfo(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)

	got, err := findSummary(t, tx, &fakeAddressDirectory{}, userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}
	if got.PersonalInfoID != nil || got.PhoneNumber != nil ||
		got.Birthday != nil || got.Gender != nil {
		t.Errorf("個人情報 = %+v, want すべてnil", got)
	}
	if got.ProfileCompleted {
		t.Error("ProfileCompleted = true, want false")
	}
}

func TestFindProfileSummary_PersonalInfoID(t *testing.T) {
	tx := mustBegin(t)
	userID := insertUser(t, tx, nil)
	insertPersonalInfo(t, tx, insertUser(t, tx, nil), map[string]any{"gender": 0})
	infoID := insertPersonalInfo(t, tx, userID, map[string]any{"gender": 1})

	got, err := findSummary(t, tx, &fakeAddressDirectory{}, userID)
	if err != nil {
		t.Fatalf("FindProfileSummary() error = %v", err)
	}
	if got.PersonalInfoID == nil || *got.PersonalInfoID != infoID {
		t.Errorf("PersonalInfoID = %v, want %d", got.PersonalInfoID, infoID)
	}
}

func TestFindProfileSummary_PhoneNumber(t *testing.T) {
	tests := []struct {
		name  string
		phone any
		want  *string
	}{
		{name: "NULLはnil", phone: nil, want: nil},
		{name: "空文字は空文字のまま", phone: "", want: ptr("")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := mustBegin(t)
			userID := insertUser(t, tx, nil)
			insertPersonalInfo(t, tx, userID, map[string]any{"phone_number": tt.phone, "gender": 0})

			got, err := findSummary(t, tx, &fakeAddressDirectory{}, userID)
			if err != nil {
				t.Fatalf("FindProfileSummary() error = %v", err)
			}
			if (got.PhoneNumber == nil) != (tt.want == nil) ||
				(got.PhoneNumber != nil && *got.PhoneNumber != *tt.want) {
				t.Errorf("PhoneNumber = %v, want %v", got.PhoneNumber, tt.want)
			}
		})
	}
}

func TestFindProfileSummary_ProfileCompleted(t *testing.T) {
	tx := mustBegin(t)
	addressID := insertAddress(t, tx)
	dir := &fakeAddressDirectory{found: true}
	full := map[string]any{"phone_number": "0312345678", "birthday": "2000-01-01", "gender": 0}

	tests := []struct {
		name    string
		address any
		info    map[string]any
		want    bool
	}{
		{name: "住所・電話番号・生年月日・性別がそろう", address: addressID, info: full, want: true},
		{name: "住所なし", address: nil, info: full},
		{name: "電話番号が空文字", address: addressID, info: map[string]any{
			"phone_number": "", "birthday": "2000-01-01", "gender": 0,
		}},
		{name: "生年月日なし", address: addressID, info: map[string]any{
			"phone_number": "0312345678", "gender": 0,
		}},
		{name: "性別なし", address: addressID, info: map[string]any{
			"phone_number": "0312345678", "birthday": "2000-01-01",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := insertUser(t, tx, map[string]any{"address_id": tt.address})
			insertPersonalInfo(t, tx, userID, tt.info)

			got, err := findSummary(t, tx, dir, userID)
			if err != nil {
				t.Fatalf("FindProfileSummary() error = %v", err)
			}
			if got.ProfileCompleted != tt.want {
				t.Errorf("ProfileCompleted = %v, want %v", got.ProfileCompleted, tt.want)
			}
		})
	}
}

func TestFindProfileSummary_UserNotFound(t *testing.T) {
	tx := mustBegin(t)

	_, err := findSummary(t, tx, &fakeAddressDirectory{}, 4000000000)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("FindProfileSummary() error = %v, want gorm.ErrRecordNotFound を含む", err)
	}
}
