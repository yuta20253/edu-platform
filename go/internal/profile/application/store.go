package application

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// ProfileAccountStore は、users テーブルのうち、プロフィールの更新が扱う列を読み書きします。
type ProfileAccountStore struct {
	db *gorm.DB
}

// NewProfileAccountStore は ProfileAccountStore を返します。
func NewProfileAccountStore(db *gorm.DB) *ProfileAccountStore {
	return &ProfileAccountStore{db: db}
}

// FindByUserID は、指定したユーザーを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - *ProfileAccount: ユーザー
//   - error: 失敗の内容
//
// エラー:
//   - gorm.ErrRecordNotFound を含むエラー: ユーザーが存在しない
func (s *ProfileAccountStore) FindByUserID(
	ctx context.Context,
	userID uint,
) (*ProfileAccount, error) {
	var account ProfileAccount
	if err := s.db.WithContext(ctx).Where("id = ?", userID).Take(&account).Error; err != nil {
		return nil, fmt.Errorf("ユーザーの取得に失敗しました: %w", err)
	}

	return &account, nil
}

// Update は、name・name_kana・address_id・updated_at を account の値で置き換えます。
//
// 概要:
// ゼロ値（空文字・NULL）も書き込み、authentication Context が持つ他の列は更新しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - account: 更新後の値を持つユーザー
//
// 戻り値:
//   - error: 失敗の内容
func (s *ProfileAccountStore) Update(ctx context.Context, account *ProfileAccount) error {
	err := s.db.WithContext(ctx).Model(&ProfileAccount{}).
		Where("id = ?", account.UserID).
		Select("name", "name_kana", "address_id", "updated_at").
		Updates(account).Error
	if err != nil {
		return fmt.Errorf("ユーザーの更新に失敗しました: %w", err)
	}

	return nil
}

// SchoolClassGradeID は、学級の grade_id を返します。
//
// 概要:
// school_classes は他Contextのテーブルですが、学級と学年の一致の検証のために、この列だけを読みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - schoolClassID: 学級の識別子
//
// 戻り値:
//   - *uint: grade_id。学級が存在しない場合は nil
//   - error: 失敗の内容
func (s *ProfileAccountStore) SchoolClassGradeID(
	ctx context.Context,
	schoolClassID uint,
) (*uint, error) {
	var gradeIDs []uint
	err := s.db.WithContext(ctx).Table("school_classes").
		Where("id = ?", schoolClassID).Limit(1).Pluck("grade_id", &gradeIDs).Error
	if err != nil {
		return nil, fmt.Errorf("学級の学年の取得に失敗しました: %w", err)
	}

	if len(gradeIDs) == 0 {
		return nil, nil
	}

	return &gradeIDs[0], nil
}

// PersonalInfoStore は、user_personal_infos テーブルを読み書きします。
type PersonalInfoStore struct {
	db *gorm.DB
}

// NewPersonalInfoStore は PersonalInfoStore を返します。
func NewPersonalInfoStore(db *gorm.DB) *PersonalInfoStore {
	return &PersonalInfoStore{db: db}
}

// FindByUserID は、指定したユーザーの個人情報を返します。
//
// 概要:
// deleted_at は条件にしません。複数行ある場合は id が最小の1行を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - *PersonalInfo: 個人情報。存在しない場合は nil
//   - error: 失敗の内容
func (s *PersonalInfoStore) FindByUserID(ctx context.Context, userID uint) (*PersonalInfo, error) {
	var infos []PersonalInfo
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("id").Limit(1).Find(&infos).Error
	if err != nil {
		return nil, fmt.Errorf("個人情報の取得に失敗しました: %w", err)
	}

	if len(infos) == 0 {
		return nil, nil
	}

	return &infos[0], nil
}

// Create は、個人情報を1件追加します。
//
// 概要:
// 採番された id は info.ID に入ります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - info: 追加する個人情報
//
// 戻り値:
//   - error: 失敗の内容
func (s *PersonalInfoStore) Create(ctx context.Context, info *PersonalInfo) error {
	if err := s.db.WithContext(ctx).Create(info).Error; err != nil {
		return fmt.Errorf("個人情報の作成に失敗しました: %w", err)
	}

	return nil
}

// Update は、個人情報の phone_number・birthday・gender・updated_at を置き換えます。
//
// 概要:
// id と user_id が一致する行が対象です。空値も書き込みます。
// user_id が一致しない行は更新せず、更新件数は見ません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - info: 更新後の値を持つ個人情報
//
// 戻り値:
//   - error: 失敗の内容
func (s *PersonalInfoStore) Update(ctx context.Context, info *PersonalInfo) error {
	err := s.db.WithContext(ctx).Model(&PersonalInfo{}).
		Where("id = ? AND user_id = ?", info.ID, info.UserID).
		Select("phone_number", "birthday", "gender", "updated_at").
		Updates(info).Error
	if err != nil {
		return fmt.Errorf("個人情報の更新に失敗しました: %w", err)
	}

	return nil
}

// UpdateProfile は、ユーザーの氏名・氏名カナ・住所と個人情報を更新します。
//
// 概要:
// 1つのトランザクションで更新します。
// info.ID が0なら個人情報を新規作成し、0でなければ info.ID の行を更新します。
// 呼び出し元のトランザクションが ctx にあれば、それに参加します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続
//   - account: 更新後の値を持つユーザー
//   - info: 更新後の値を持つ個人情報
//
// 戻り値:
//   - error: 失敗の内容
func UpdateProfile(
	ctx context.Context,
	db *gorm.DB,
	account *ProfileAccount,
	info *PersonalInfo,
) error {
	return gormtx.RunInTx(ctx, db, func(ctx context.Context, tx *gorm.DB) error {
		if err := NewProfileAccountStore(tx).Update(ctx, account); err != nil {
			return err
		}

		infos := NewPersonalInfoStore(tx)
		if info.ID == 0 {
			return infos.Create(ctx, info)
		}

		return infos.Update(ctx, info)
	})
}
