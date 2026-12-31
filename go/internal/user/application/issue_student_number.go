package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// IssueStudentNumber は、生徒に一意の生徒番号を割り当てます。
//
// 概要:
// 書式は「高校の学校コード-8桁の英数字大文字」で、既存の全ユーザー（論理削除済みを含む）と
// 重複しなくなるまで、最大 maxStudentNumberAttempts 回まで発行し直します。
// 学校コードを取得できない場合・上限を超えた場合は内部エラーです。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - string: 生徒番号
//   - error: 失敗の内容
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
