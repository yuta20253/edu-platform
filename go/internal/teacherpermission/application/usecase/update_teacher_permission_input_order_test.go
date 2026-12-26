package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
)

// 本文の形の誤りは、Rails現行と同じ位置で返します。
// 本文のキーの欠落（RequestError）は権限判定の後・lock_versionの確認の位置、
// 項目の誤り（FieldError）と不正なgrade_scopeは、保護ルールの後です。

var (
	errRequest = errors.New("request error")
	errField   = errors.New("field error")
)

func (e *updateEnv) execWith(
	op dto.Operator, target uint, mutate func(*dto.UpdateTeacherPermissionCommand),
) error {
	cmd := dto.UpdateTeacherPermissionCommand{
		Operator: op, TeacherID: target, GradeScope: "own_grade", LockVersion: ptr(targetVersion),
	}
	mutate(&cmd)

	_, err := e.uc.Execute(context.Background(), cmd)

	return err
}

func TestUpdateTeacherPermission_inputOrder(t *testing.T) {
	t.Run("不正なgrade_scopeでも、対象不在が先に返る", func(t *testing.T) {
		e := newUpdateEnv(t)

		err := e.execWith(teacherOp(operatorID), 9999, func(c *dto.UpdateTeacherPermissionCommand) {
			c.GradeScope = "invalid"
		})
		e.wantNoUpdate(t, err, usecase.ErrTargetTeacherNotFound)
	})

	t.Run("不正なgrade_scopeでも、権限不足が先に返る", func(t *testing.T) {
		e := newUpdateEnv(t)

		err := e.execWith(teacherOp(deniedOp), targetID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.GradeScope = "invalid"
		})
		e.wantNoUpdate(t, err, domainerrors.ErrPermissionDenied)
	})

	t.Run("不正なgrade_scopeでも、自己更新が先に返る", func(t *testing.T) {
		e := newUpdateEnv(t)

		err := e.execWith(teacherOp(operatorID), operatorID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.GradeScope = "invalid"
		})
		e.wantNoUpdate(t, err, domainerrors.ErrSelfUpdateNotAllowed)
	})

	t.Run("RequestErrorは権限判定の後に返り、lock_versionと保護ルールより先", func(t *testing.T) {
		e := newUpdateEnv(t)

		err := e.execWith(teacherOp(deniedOp), targetID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.RequestError = errRequest
		})
		e.wantNoUpdate(t, err, domainerrors.ErrPermissionDenied)

		err = e.execWith(teacherOp(operatorID), operatorID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.RequestError = errRequest
			c.LockVersion = nil
		})
		e.wantNoUpdate(t, err, errRequest)
	})

	t.Run("FieldErrorは保護ルールの後に返る", func(t *testing.T) {
		e := newUpdateEnv(t)

		err := e.execWith(teacherOp(operatorID), operatorID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.FieldError = errField
		})
		e.wantNoUpdate(t, err, domainerrors.ErrSelfUpdateNotAllowed)

		err = e.execWith(teacherOp(operatorID), targetID, func(c *dto.UpdateTeacherPermissionCommand) {
			c.FieldError = errField
		})
		e.wantNoUpdate(t, err, errField)
	})
}
