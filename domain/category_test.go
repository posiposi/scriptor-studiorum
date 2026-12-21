package domain_test

import (
	"errors"
	"strings"
	"testing"

	"app/domain"
)

func TestNewCategoryName(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "そのまま使う", input: "Go", want: "Go"},
		{name: "前後の空白を取り除く", input: "  Go ", want: "Go"},
		{name: "前後の全角空白を取り除く", input: "\u3000Go\u3000", want: "Go"},
		{name: "半角カナを全角にする", input: "ｶﾃｺﾞﾘ", want: "カテゴリ"},
		{name: "全角英数を半角にする", input: "Ｇｏ１", want: "Go1"},
		{name: "大文字と小文字は変えない", input: "go", want: "go"},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 50), want: strings.Repeat("あ", 50)},
		{name: "正規化した後の文字数が上限以内", input: strings.Repeat("ｶﾞ", 50), want: strings.Repeat("ガ", 50)},
		{name: "空", input: "", wantErr: domain.ErrCategoryNameRequired},
		{name: "空白のみ", input: " \u3000 ", wantErr: domain.ErrCategoryNameRequired},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 51), wantErr: domain.ErrCategoryNameTooLong},
		{name: "正規化した後の文字数が上限を超える", input: strings.Repeat("㌀", 13), wantErr: domain.ErrCategoryNameTooLong},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewCategoryName(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewCategoryName(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.String() != tc.want {
				t.Errorf("NewCategoryName(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
