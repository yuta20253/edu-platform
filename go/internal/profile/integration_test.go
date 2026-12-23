package profile_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// summaryReader は、CurrentUserReader の偽物です。認証側の項目は固定で、
// 氏名・個人情報・住所・profile_completed は、本Contextの FindProfileSummary の結果を返します。
type summaryReader struct {
	profile *profile.Context
}

func (r *summaryReader) FindCurrentUser(
	ctx context.Context, userID uint,
) (profile.CurrentUserView, error) {
	s, err := r.profile.FindProfileSummary(ctx, userID)
	if err != nil {
		return profile.CurrentUserView{}, err
	}

	view := profile.CurrentUserView{
		ID: userID, Name: s.Name, NameKana: s.NameKana, Email: "a@example.com",
		ProfileCompleted: s.ProfileCompleted, Address: s.Address,
		UserRole:   profile.UserRoleView{ID: 1, Name: "student"},
		HighSchool: &profile.HighSchoolView{ID: 1, Name: "高校"},
		Grade:      &profile.GradeView{ID: 1, Year: 1, DisplayName: "1年"},
	}
	if s.PersonalInfoID != nil {
		view.UserPersonalInfo = &profile.PersonalInfoView{
			ID: *s.PersonalInfoID, PhoneNumber: s.PhoneNumber, Birthday: s.Birthday, Gender: s.Gender,
		}
	}

	return view, nil
}

// newIntegrationRouter は、実際のStore・Handler・ルートを、認証Middlewareをテスト用にして組み立てます。
func newIntegrationRouter(tx *gorm.DB, userID uint) *gin.Engine {
	reader := &summaryReader{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := profile.NewContext(tx, masterdata.NewContext(tx, logger), reader)
	reader.profile = ctx

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler(logger))
	ctx.RegisterRoutes(router.Group("/api/v1"), asUser(userID))

	return router
}

func userOf(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	return decodeUser(t, w)
}

func TestIntegration_PatchProfile_FullReplace(t *testing.T) {
	tx := mustBegin(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
	addressID := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
	userID := insertUser(t, tx, map[string]any{"address_id": addressID})
	infoID := testdb.Insert(t, tx, testdb.UserPersonalInfos, map[string]any{
		"user_id": userID, "phone_number": "0312345678", "birthday": "2000-01-01", "gender": 0,
	})
	router := newIntegrationRouter(tx, userID)

	// 氏名・氏名カナ・性別だけを送る。住所・電話番号・生年月日は空値になる
	user := userOf(t, patch(router, `{"name":"新","name_kana":"シン","gender":"other"}`, true))

	info, _ := user["user_personal_info"].(map[string]any)
	if user["name"] != "新" || user["address"] != nil || user["profile_completed"] != false ||
		info["id"] != float64(infoID) || info["phone_number"] != nil ||
		info["birthday"] != nil || info["gender"] != "other" {
		t.Errorf("user = %v", user)
	}

	var stored struct {
		AddressID   *uint
		PhoneNumber *string
		Birthday    *string
		Gender      int
		Rows        int
	}
	err := tx.Raw(
		"SELECT u.address_id, i.phone_number, i.birthday, i.gender,"+
			" (SELECT COUNT(*) FROM user_personal_infos WHERE user_id = u.id) AS `rows`"+
			" FROM users u JOIN user_personal_infos i ON i.user_id = u.id WHERE u.id = ?", userID,
	).Scan(&stored).Error
	if err != nil {
		t.Fatalf("保存された値の取得に失敗しました: %v", err)
	}
	if stored.AddressID != nil || stored.PhoneNumber != nil || stored.Birthday != nil ||
		stored.Gender != 2 || stored.Rows != 1 {
		t.Errorf("保存された値 = %+v, want 住所・電話番号・生年月日がNULL、gender=2、1行のまま", stored)
	}
}

func TestIntegration_ProfileCompletedToggles(t *testing.T) {
	tx := mustBegin(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
	addressID := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
	userID := insertUser(t, tx, nil)
	router := newIntegrationRouter(tx, userID)

	full := `{"name":"新","name_kana":"シン","gender":"male","phone_number":"0312345678",` +
		`"birthday":"2000-01-01","address_id":` + strconv.FormatUint(uint64(addressID), 10) + `}`

	t.Run("全項目の登録後はtrue", func(t *testing.T) {
		if got := userOf(t, patch(router, full, true))["profile_completed"]; got != true {
			t.Errorf("profile_completed = %v, want true", got)
		}
	})

	t.Run("一部を空値で更新するとfalseに戻る", func(t *testing.T) {
		withoutBirthday := `{"name":"新","name_kana":"シン","gender":"male","phone_number":"0312345678",` +
			`"address_id":` + strconv.FormatUint(uint64(addressID), 10) + `}`

		if got := userOf(t, patch(router, withoutBirthday, true))["profile_completed"]; got != false {
			t.Errorf("profile_completed = %v, want false", got)
		}
	})

	t.Run("再び全項目を登録するとtrue", func(t *testing.T) {
		if got := userOf(t, patch(router, full, true))["profile_completed"]; got != true {
			t.Errorf("profile_completed = %v, want true", got)
		}
	})
}
