package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/user/infrastructure"
)

const (
	// maxStudentNumberAttempts は生徒番号の発行の試行回数の上限です（実行計画書 U-7）。
	maxStudentNumberAttempts = 10
	// studentNumberCodeLength は学校コードに続くコード本体の桁数（8桁）です。
	studentNumberCodeLength = 8
	studentNumberDelimiter  = "-"
	studentNumberAlphabet   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var errStudentNumberExhausted = errors.New("生徒番号の発行が上限回数を超えました")

// IssueStudentNumber は生徒に一意の生徒番号を割り当てます。
// 書式は「高校の学校コード-8桁の英数字大文字」で、既存の全ユーザー（論理削除済みを含む）と
// 重複しなくなるまで、最大 maxStudentNumberAttempts 回まで発行し直します。
// 学校コードを取得できない場合・上限を超えた場合は内部エラーです。
func (s *Service) IssueStudentNumber(ctx context.Context, highSchoolID uint) (string, error) {
	schoolCode, err := s.findSchoolCode(ctx, highSchoolID)
	if err != nil {
		return "", err
	}

	for range maxStudentNumberAttempts {
		number, available, err := s.nextStudentNumber(ctx, schoolCode)
		if err != nil {
			return "", err
		}

		if available {
			return number, nil
		}
	}

	return "", apperror.NewInternal(errStudentNumberExhausted)
}

// findSchoolCode は生徒番号に使う高校の学校コードを取得します。取得できない・未設定の場合は内部エラーです。
func (s *Service) findSchoolCode(ctx context.Context, highSchoolID uint) (string, error) {
	schoolCode, err := s.schoolCodeReader.FindSchoolCode(ctx, highSchoolID)
	if err != nil {
		return "", apperror.NewInternal(
			fmt.Errorf("高校(id=%d)の学校コードの取得に失敗しました: %w", highSchoolID, err))
	}

	if schoolCode == "" {
		return "", apperror.NewInternal(
			fmt.Errorf("高校(id=%d)の学校コードが設定されていません", highSchoolID))
	}

	return schoolCode, nil
}

// nextStudentNumber は生徒番号を1つ生成し、既存の全ユーザー（論理削除済みを含む）で
// 未使用かどうかを返します。
func (s *Service) nextStudentNumber(ctx context.Context, schoolCode string) (string, bool, error) {
	code, err := s.studentNumberCode()
	if err != nil {
		return "", false, apperror.NewInternal(err)
	}

	number := schoolCode + studentNumberDelimiter + code

	exists, err := infrastructure.StudentNumberExists(ctx, s.db, number)
	if err != nil {
		return "", false, apperror.NewInternal(err)
	}

	return number, !exists, nil
}

// randomStudentNumberCode は8桁の英数字大文字を crypto/rand で生成します。
func randomStudentNumberCode() (string, error) {
	limit := big.NewInt(int64(len(studentNumberAlphabet)))
	code := make([]byte, studentNumberCodeLength)

	for i := range code {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", fmt.Errorf("生徒番号の生成に失敗しました: %w", err)
		}

		code[i] = studentNumberAlphabet[n.Int64()]
	}

	return string(code), nil
}
