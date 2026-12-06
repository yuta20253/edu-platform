package config

import (
	"strings"
	"testing"
)

func TestConfig_ValidateAuthKeys(t *testing.T) {
	for _, tt := range authKeysCases() {
		t.Run(tt.name, func(t *testing.T) {
			c := &Config{JWTSecretKey: tt.jwtKey, SecretKeyBase: tt.secretBase}

			err := c.ValidateAuthKeys()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("ValidateAuthKeys() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateAuthKeys() error = nil, want error")
			}

			for _, s := range tt.wantContains {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q does not contain %q", err.Error(), s)
				}
			}

			for _, s := range tt.wantAbsent {
				if strings.Contains(err.Error(), s) {
					t.Errorf("error %q must not contain %q", err.Error(), s)
				}
			}
		})
	}
}
