package application

import (
	"regexp"
	"testing"
)

func TestRandomStudentNumberCode(t *testing.T) {
	pattern := regexp.MustCompile(`^[A-Z0-9]{8}$`)
	seen := map[string]bool{}

	for range 200 {
		code, err := randomStudentNumberCode()
		if err != nil || !pattern.MatchString(code) {
			t.Fatalf("randomStudentNumberCode() = %q, %v, want 8桁の英数字大文字", code, err)
		}

		seen[code] = true
	}

	if len(seen) < 190 {
		t.Errorf("200回の生成で異なる値が %d 件, want ほぼすべて異なる", len(seen))
	}
}
