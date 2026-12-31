package application

import (
	"context"
	"errors"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

// CreateStudentAccount は、生徒アカウント本体を作成し、招待メールの送信を依頼します。
//
// 概要:
// 生徒番号は本Contextが発行します。常に招待待ちで作成し、送信依頼を同じトランザクションで jobs へ登録します。
// ctx にトランザクションがあればそれに参加します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - in: 生徒アカウントの入力値
//
// 戻り値:
//   - UserAttributes: 作成したユーザーの基本属性
//   - error: 失敗の内容
//
// エラー:
//   - ValidationError（422）: 入力の不備、または使用済みのメールアドレス
func (s *Service) CreateStudentAccount(
	ctx context.Context,
	in CreateStudentAccountInput,
) (UserAttributes, error) {
	email := normalizeEmail(in.Email)

	var v validationErrors

	validateNameLength(&v, fieldName, in.Name)
	validateNameLength(&v, fieldNameKana, in.NameKana)

	if err := s.validateEmail(ctx, &v, email); err != nil {
		return UserAttributes{}, err
	}

	if in.HighSchoolID == 0 {
		v.add(fieldHighSchoolID, msgRequired)
	}

	if in.GradeID == 0 {
		v.add(fieldGradeID, msgRequired)
	}

	if err := v.err(); err != nil {
		return UserAttributes{}, err
	}

	cred, err := newCredentials()
	if err != nil {
		return UserAttributes{}, err
	}

	p := infrastructure.CreateUserParams{
		Email:                  email,
		Name:                   &in.Name,
		NameKana:               &in.NameKana,
		RoleName:               roleNames[RoleStudent],
		HighSchoolID:           &in.HighSchoolID,
		GradeID:                &in.GradeID,
		SchoolClassID:          in.SchoolClassID,
		EncryptedPassword:      cred.encryptedPassword,
		JTI:                    cred.jti,
		PasswordResetRequired:  true,
		EnqueueInvitationEmail: true,
	}

	id, number, err := s.createStudent(ctx, p, in.HighSchoolID)
	if err != nil {
		return UserAttributes{}, err
	}

	p.StudentNumber = &number

	return createdAttributes(id, RoleStudent, p), nil
}

// createStudent は、生徒番号を発行して作成します。
//
// 概要:
// 学校コードは1回だけ取得し、「番号の生成→重複確認→保存」を合わせて最大 maxStudentNumberAttempts 回まで行います。
// 重複確認で使用済みの場合と、保存時に生徒番号の一意制約に違反した場合（発行後に他の作成が
// 同じ番号を使った場合）は、エラーにせず番号を生成し直します。上限を超えた場合は内部エラーです。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - p: 作成するユーザーの値
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - uint: 作成したユーザーの識別子
//   - string: 発行した生徒番号
//   - error: 失敗の内容
//
// エラー:
//   - ValidationError（422）: 使用済みのメールアドレス
func (s *Service) createStudent(
	ctx context.Context,
	p infrastructure.CreateUserParams,
	highSchoolID uint,
) (uint, string, error) {
	schoolCode, err := s.findSchoolCode(ctx, highSchoolID)
	if err != nil {
		return 0, "", err
	}

	for range maxStudentNumberAttempts {
		number, available, err := s.nextStudentNumber(ctx, schoolCode)
		if err != nil {
			return 0, "", err
		}

		if !available {
			continue
		}

		p.StudentNumber = &number

		id, err := s.createUser(ctx, p)
		if errors.Is(err, infrastructure.ErrStudentNumberTaken) {
			continue
		}

		if err != nil {
			return 0, "", err
		}

		return id, number, nil
	}

	return 0, "", apperror.NewInternal(errStudentNumberExhausted)
}
