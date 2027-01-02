package entity_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/valueobject"
)

// auditParams は、生成に成功する値を返す関数を返します。
func auditParams(t *testing.T) func() entity.AccountLinkAuditParams {
	t.Helper()

	studentNumber, err := valueobject.NewStudentNumber("ABC-123")
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	return func() entity.AccountLinkAuditParams {
		return entity.AccountLinkAuditParams{
			UserID:        1,
			MergedUserID:  2,
			StudentNumber: studentNumber,
			HighSchoolID:  3,
			GradeID:       4,
			SchoolClassID: uintPtr(5),
			Result:        valueobject.NewAccountLinkResultSuccess(),
			CreatedAt:     time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC),
		}
	}
}

func TestNewAccountLinkAudit(t *testing.T) {
	validParams := auditParams(t)
	studentNumber, createdAt := validParams().StudentNumber, validParams().CreatedAt

	t.Run("指定した値を持つ", func(t *testing.T) {
		got, err := entity.NewAccountLinkAudit(validParams())
		if err != nil {
			t.Fatalf("NewAccountLinkAudit() error = %v", err)
		}

		if got.ID() != 0 || got.UserID() != 1 || got.MergedUserID() != 2 ||
			got.StudentNumber() != studentNumber || got.HighSchoolID() != 3 || got.GradeID() != 4 ||
			got.SchoolClassID() == nil || *got.SchoolClassID() != 5 ||
			!got.Result().IsSuccess() || !got.CreatedAt().Equal(createdAt) {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("クラスは未設定でもよい", func(t *testing.T) {
		params := validParams()
		params.SchoolClassID = nil

		got, err := entity.NewAccountLinkAudit(params)

		if err != nil || got.SchoolClassID() != nil {
			t.Errorf("got = %+v, %v", got, err)
		}
	})
}

func TestNewAccountLinkAudit_IDが0(t *testing.T) {
	validParams := auditParams(t)

	for _, tt := range []struct {
		name   string
		modify func(p *entity.AccountLinkAuditParams)
	}{
		{name: "UserIDが0", modify: func(p *entity.AccountLinkAuditParams) { p.UserID = 0 }},
		{name: "MergedUserIDが0", modify: func(p *entity.AccountLinkAuditParams) { p.MergedUserID = 0 }},
		{name: "HighSchoolIDが0", modify: func(p *entity.AccountLinkAuditParams) { p.HighSchoolID = 0 }},
		{name: "GradeIDが0", modify: func(p *entity.AccountLinkAuditParams) { p.GradeID = 0 }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := validParams()
			tt.modify(&params)

			if _, err := entity.NewAccountLinkAudit(params); err == nil {
				t.Error("error = nil, want error")
			}
		})
	}
}
