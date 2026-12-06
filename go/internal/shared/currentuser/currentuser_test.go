package currentuser_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

func withUser(id uint, role string) context.Context {
	return currentuser.WithUser(context.Background(), currentuser.User{AccountID: id, Role: role})
}

func TestFromContext(t *testing.T) {
	tests := []struct {
		name   string
		ctx    context.Context
		want   currentuser.User
		wantOK bool
	}{
		{name: "WithUserで入れた値が読める",
			ctx:    withUser(7, "teacher"),
			want:   currentuser.User{AccountID: 7, Role: "teacher"},
			wantOK: true},
		{name: "値が無いcontextではok == false", ctx: context.Background(), wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := currentuser.FromContext(tt.ctx)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("FromContext() = (%+v, %v), want (%+v, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestRoleFromContext(t *testing.T) {
	tests := []struct {
		name   string
		ctx    context.Context
		want   string
		wantOK bool
	}{
		{name: "WithUserで入れたロールが読める",
			ctx:    withUser(1, "admin"),
			want:   "admin",
			wantOK: true},
		{name: "値が無いcontextではok == false", ctx: context.Background(), wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := currentuser.RoleFromContext(tt.ctx)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("RoleFromContext() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
