package application

import "testing"

func TestDisplayNameOf(t *testing.T) {
	tests := []struct {
		name string
		year int
		want string
	}{
		{name: "年次0は中３生", year: 0, want: "中３生"},
		{name: "年次1は高１生", year: 1, want: "高１生"},
		{name: "年次2は高２生", year: 2, want: "高２生"},
		{name: "年次3は高３生", year: 3, want: "高３生"},
		{name: "年次4は高卒生", year: 4, want: "高卒生"},
		{name: "年次5は新高１生", year: 5, want: "新高１生"},
		{name: "年次6は新高２生", year: 6, want: "新高２生"},
		{name: "年次7は新高３生", year: 7, want: "新高３生"},
		{name: "年次-1は表を末尾から数えた新高３生", year: -1, want: "新高３生"},
		{name: "年次-8は表を末尾から数えた中３生", year: -8, want: "中３生"},
		{name: "年次8は不明", year: 8, want: "不明"},
		{name: "年次-9は不明", year: -9, want: "不明"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := displayNameOf(tt.year); got != tt.want {
				t.Errorf("displayNameOf(%d) = %q, want %q", tt.year, got, tt.want)
			}
		})
	}
}
