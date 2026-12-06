package middleware_test

import "testing"

func TestAuthMiddleware(t *testing.T) {
	for _, tt := range append(authAcceptedCases(), authRejectedCases()...) {
		t.Run(tt.name, func(t *testing.T) {
			got := runAuth(t, tt.verify, tt.header, tt.cookie)

			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d", got.status, tt.wantStatus)
			}

			if tt.wantBody != "" && got.body != tt.wantBody {
				t.Errorf("body = %q, want %q", got.body, tt.wantBody)
			}

			if tt.verify.calls != tt.wantCalls || tt.verify.token != tt.wantToken {
				t.Errorf("verify calls = %d token = %q, want %d / %q",
					tt.verify.calls, tt.verify.token, tt.wantCalls, tt.wantToken)
			}

			if got.handlerCalled != tt.wantHandler {
				t.Errorf("handlerCalled = %v, want %v", got.handlerCalled, tt.wantHandler)
			}

			if got.gotUserOK != tt.wantUserFound || (tt.wantUserFound && got.gotUser != validUser) {
				t.Errorf("FromContext = (%+v, %v), want (%+v, %v)",
					got.gotUser, got.gotUserOK, validUser, tt.wantUserFound)
			}
		})
	}
}
