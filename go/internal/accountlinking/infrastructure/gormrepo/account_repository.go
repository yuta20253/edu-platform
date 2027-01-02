package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// mysqlDuplicateEntry は、MySQLの一意制約違反のエラー番号です。
const mysqlDuplicateEntry = 1062

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository は AccountRepository を返します。
func NewAccountRepository(db *gorm.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

// FindMergeCandidateByStudentNumber は、生徒番号で統合元の候補を探します。
//
// 概要:
// 削除されていないアカウントだけを対象にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - studentNumber: 生徒番号
//
// 戻り値:
//   - *entity.MergeCandidateAccount: 統合元の候補
//   - error: 失敗の内容
//
// エラー:
//   - domainerrors.ErrMergeCandidateNotFound: 該当するアカウントが無い
func (r *accountRepository) FindMergeCandidateByStudentNumber(
	ctx context.Context,
	studentNumber valueobject.StudentNumber,
) (*entity.MergeCandidateAccount, error) {
	var m UserModel
	err := gormtx.DBFromContext(ctx, r.db).
		Where("student_number = ? AND deleted_at IS NULL", studentNumber.String()).
		Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domainerrors.ErrMergeCandidateNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("統合元アカウントの取得に失敗しました: %w", err)
	}

	return toMergeCandidateEntity(m)
}

// FindTargetAccountByID は、統合先のアカウントを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *entity.TargetAccount: 統合先のアカウント
//   - error: 失敗の内容
func (r *accountRepository) FindTargetAccountByID(
	ctx context.Context,
	userID uint,
) (*entity.TargetAccount, error) {
	var m UserModel
	if err := gormtx.DBFromContext(ctx, r.db).Where("id = ?", userID).Take(&m).Error; err != nil {
		return nil, fmt.Errorf("統合先アカウントの取得に失敗しました: %w", err)
	}

	return toTargetAccountEntity(m)
}

// UpdateRegistration は、統合先の学籍情報を更新します。
//
// 概要:
// 値の無い列は NULL で更新します。
// 生徒番号が他の利用者と重複した場合のエラーは、DBのエラー文を含めません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - target: 学籍情報をコピーした統合先
//
// 戻り値:
//   - error: 失敗の内容
func (r *accountRepository) UpdateRegistration(
	ctx context.Context,
	target *entity.TargetAccount,
) error {
	m := fromTargetAccountEntity(target)
	err := gormtx.DBFromContext(ctx, r.db).
		Model(&UserModel{}).
		Where("id = ?", m.ID).
		Updates(map[string]any{
			"high_school_id":  m.HighSchoolID,
			"grade_id":        m.GradeID,
			"school_class_id": m.SchoolClassID,
			"student_number":  m.StudentNumber,
		}).Error
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
		// DBのエラー文には重複した生徒番号が含まれ、ログに出るため、包まない
		return fmt.Errorf("統合先アカウント(user_id=%d)の生徒番号が他の利用者と重複しています", m.ID)
	}
	if err != nil {
		return fmt.Errorf("統合先アカウントの学籍情報の更新に失敗しました: %w", err)
	}

	return nil
}

// MarkMerged は、統合元を論理削除し、生徒番号を空にします。
//
// 概要:
// 生徒番号は一意制約があるため、空文字ではなく NULL にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - candidate: 統合元
//
// 戻り値:
//   - error: 失敗の内容
func (r *accountRepository) MarkMerged(
	ctx context.Context,
	candidate *entity.MergeCandidateAccount,
) error {
	err := gormtx.DBFromContext(ctx, r.db).
		Model(&UserModel{}).
		Where("id = ?", candidate.ID()).
		Updates(map[string]any{
			"deleted_at":     time.Now().UTC(),
			"student_number": nil,
		}).Error
	if err != nil {
		return fmt.Errorf("統合元アカウントの論理削除に失敗しました: %w", err)
	}

	return nil
}

// toMergeCandidateEntity は、users の行を統合元の Entity に変換します。
//
// 引数:
//   - m: 生徒番号を持つ行
//
// 戻り値:
//   - *entity.MergeCandidateAccount: 統合元
//   - error: 行の値が不正な場合の失敗
func toMergeCandidateEntity(m UserModel) (*entity.MergeCandidateAccount, error) {
	studentNumber, err := valueobject.NewStudentNumber(deref(m.StudentNumber))
	if err != nil {
		// 保存されている値の不正は利用者の入力の誤りではないため、%w では包まない
		return nil, fmt.Errorf("統合元アカウント(id=%d)の生徒番号が不正です: %v", m.ID, err)
	}

	candidate, err := entity.NewMergeCandidateAccount(
		m.ID, m.HighSchoolID, m.GradeID, m.SchoolClassID,
		studentNumber, m.PasswordResetRequired, m.DeletedAt)
	if err != nil {
		return nil, fmt.Errorf("統合元アカウントの再構築に失敗しました: %w", err)
	}

	return candidate, nil
}

// toTargetAccountEntity は、users の行を統合先の Entity に変換します。
//
// 引数:
//   - m: 行
//
// 戻り値:
//   - *entity.TargetAccount: 統合先
//   - error: 失敗の内容
func toTargetAccountEntity(m UserModel) (*entity.TargetAccount, error) {
	target, err := entity.NewTargetAccount(entity.TargetAccountParams{
		ID:               m.ID,
		HighSchoolID:     m.HighSchoolID,
		GradeID:          m.GradeID,
		SchoolClassID:    m.SchoolClassID,
		HasStudentNumber: strings.TrimSpace(deref(m.StudentNumber)) != "",
		Name:             deref(m.Name),
		NameKana:         deref(m.NameKana),
		HasUserRole:      m.UserRoleID != nil,
	})
	if err != nil {
		return nil, fmt.Errorf("統合先アカウントの再構築に失敗しました: %w", err)
	}

	return target, nil
}

// fromTargetAccountEntity は、統合先の学籍情報を users の行に変換します。
//
// 引数:
//   - target: 統合先
//
// 戻り値:
//   - UserModel: 識別子と学籍情報の列を持つ行
func fromTargetAccountEntity(target *entity.TargetAccount) UserModel {
	m := UserModel{
		ID:            target.ID(),
		HighSchoolID:  target.HighSchoolID(),
		GradeID:       target.GradeID(),
		SchoolClassID: target.SchoolClassID(),
	}
	if studentNumber := target.StudentNumber(); studentNumber != nil {
		value := studentNumber.String()
		m.StudentNumber = &value
	}

	return m
}

// deref は、s の指す文字列を返します。nil なら空文字です。
//
// 引数:
//   - s: 文字列
//
// 戻り値:
//   - string: 文字列
func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
