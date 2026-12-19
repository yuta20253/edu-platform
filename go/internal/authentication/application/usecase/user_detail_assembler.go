package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
)

// UserDetailAssembler は、ユーザー情報一式を合成します。
type UserDetailAssembler struct{}

// NewUserDetailAssembler は UserDetailAssembler を返します。
func NewUserDetailAssembler(
	application.HighSchoolDirectory,
	application.GradeDirectory,
	application.ProfileReader,
	application.TeacherPermissionReader,
) *UserDetailAssembler {
	return &UserDetailAssembler{}
}

// Assemble は、account と roleName からユーザー情報一式を組み立てます。
func (a *UserDetailAssembler) Assemble(
	context.Context,
	*entity.Account,
	string,
) (dto.UserDetail, error) {
	return dto.UserDetail{}, nil
}
