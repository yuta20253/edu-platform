package main

import "testing"

func TestCompare(t *testing.T) {
	const base = "package a\n\n// F は何かします。\nfunc F() int {\n\treturn 1 //nolint:mnd\n}\n"

	tests := []struct {
		name    string
		changed string
		wantErr bool
	}{
		{
			name: "コメントだけの変更",
			changed: "package a\n\n// F は、1を返します。\n//\n// 戻り値:\n//   - int: 1\n" +
				"func F() int {\n\treturn 1 //nolint:mnd\n}\n",
			wantErr: false,
		},
		{
			name:    "コードの変更",
			changed: "package a\n\nfunc F() int {\n\treturn 2 //nolint:mnd\n}\n",
			wantErr: true,
		},
		{
			name:    "ディレクティブの削除",
			changed: "package a\n\nfunc F() int {\n\treturn 1\n}\n",
			wantErr: true,
		},
		{
			name:    "ディレクティブの移動",
			changed: "package a\n\n//nolint:mnd\nfunc F() int {\n\treturn 1\n}\n",
			wantErr: true,
		},
		{
			name:    "go:buildの追加",
			changed: "//go:build linux\n\npackage a\n\nfunc F() int {\n\treturn 1 //nolint:mnd\n}\n",
			wantErr: true,
		},
	}

	// 間にトークンを挟まない移動は、行末か単独の行かで見分ける
	t.Run("行末のディレクティブを単独の行へ移動", func(t *testing.T) {
		before := "package a\n\nvar x = []int{\n\t1, //nolint:mnd\n\t2,\n}\n"
		after := "package a\n\nvar x = []int{\n\t1,\n\t//nolint:mnd\n\t2,\n}\n"

		if err := compare([]byte(before), []byte(after)); err == nil {
			t.Error("compare() error = nil, wantErr true")
		}
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := compare([]byte(base), []byte(tt.changed))

			if (err != nil) != tt.wantErr {
				t.Errorf("compare() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
