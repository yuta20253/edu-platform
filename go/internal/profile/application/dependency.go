package application

import (
	"context"
	"time"
)

// dependency.go は、profile Context が他Contextから受け取る参照手段のインターフェースと、
// 他Contextへ渡す型を宣言します。ルート直下に置くと、ルートと presentation・infrastructure が
// 互いを import する循環になるため、application/ に置きます。

// AddressDirectory は master-data が管理する住所を参照します。
type AddressDirectory interface {
	// ExistsAddress は、指定した住所が実在するかを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: 住所の識別子
	//
	// 戻り値:
	//   - bool: 実在すれば真
	//   - error: 失敗の内容
	ExistsAddress(ctx context.Context, id uint) (bool, error)
	// FindAddressByID は、指定した住所を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: 住所の識別子
	//
	// 戻り値:
	//   - AddressView: 住所
	//   - bool: 存在しない場合は偽
	//   - error: 失敗の内容
	FindAddressByID(ctx context.Context, id uint) (view AddressView, found bool, err error)
}

// AddressView は住所の参照結果です。
type AddressView struct {
	ID             uint
	PostalCode     string
	City           string
	Town           *string
	PrefectureID   *uint   // 都道府県が未設定の住所ではnil
	PrefectureName *string // 同上
}

// CurrentUserReader は、ログイン・GET /api/v1/me と同じ形のユーザー情報一式を参照します。
// 実体は authentication Context の公開操作を呼ぶアダプタです。profile は authentication を
// import しないため、Context間の循環は生じません。
type CurrentUserReader interface {
	// FindCurrentUser は、指定したユーザーの最新のユーザー情報一式を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: ユーザーの識別子
	//
	// 戻り値:
	//   - CurrentUserView: ユーザー情報一式
	//   - error: 失敗の内容
	//
	// エラー:
	//   - UnauthorizedError（401）: アカウントが存在しないか、guardian ロール
	FindCurrentUser(ctx context.Context, userID uint) (CurrentUserView, error)
}

// CurrentUserView は、ユーザー情報一式（レスポンスの12項目）です。
// 氏名・個人情報・住所・ProfileCompleted は、更新後の FindProfileSummary の結果が入ります。
type CurrentUserView struct {
	ID                uint
	Name              string
	NameKana          string
	Email             string
	ProfileCompleted  bool
	AccountLinked     *bool // 生徒のみ。生徒以外はnil
	UserPersonalInfo  *PersonalInfoView
	TeacherPermission *TeacherPermissionView // 教員のみ。設定が無い場合・教員以外はnil
	UserRole          UserRoleView
	HighSchool        *HighSchoolView
	Address           *AddressView
	Grade             *GradeView
}

// PersonalInfoView は個人情報です。未登録の場合、CurrentUserView 側がnilになります。
type PersonalInfoView struct {
	ID          uint
	PhoneNumber *string
	Birthday    *time.Time
	Gender      *string
}

// TeacherPermissionView は教員の権限設定です。
type TeacherPermissionView struct {
	ID                  uint
	GradeScope          string
	ManageOtherTeachers bool
}

// UserRoleView はロールです。
type UserRoleView struct {
	ID   uint
	Name string
}

// HighSchoolView は所属高校です。
type HighSchoolView struct {
	ID         uint
	Name       string
	CSVManaged bool
}

// GradeView は学年です。
type GradeView struct {
	ID          uint
	Year        int
	DisplayName string
}

// ProfileSummary は、profile が管理する氏名・氏名カナ・個人情報・住所と、
// プロフィールの登録が完了しているかを表します。authentication Context へ渡します。
type ProfileSummary struct {
	Name             string
	NameKana         string
	PersonalInfoID   *uint // user_personal_infosのid。個人情報が未登録の場合はnil
	PhoneNumber      *string
	Birthday         *time.Time
	Gender           *string
	Address          *AddressView
	ProfileCompleted bool
}
