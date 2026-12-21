package domain_test

import (
	"errors"
	"strings"
	"testing"

	"app/domain"
)

func TestNewUserName(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "前後の空白を取り除く", input: "  Daichi ", want: "Daichi"},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 255), want: strings.Repeat("あ", 255)},
		{name: "空", input: "", wantErr: domain.ErrUserNameRequired},
		{name: "空白のみ", input: "   ", wantErr: domain.ErrUserNameRequired},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 256), wantErr: domain.ErrUserNameTooLong},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewUserName(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewUserName(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.String() != tc.want {
				t.Errorf("NewUserName(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNewEmail(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "小文字にそろえる", input: "Learner@Example.com", want: "learner@example.com"},
		{name: "前後の空白を取り除く", input: " learner@example.com ", want: "learner@example.com"},
		{name: "空", input: "", wantErr: domain.ErrInvalidEmail},
		{name: "アットマークがない", input: "learner", wantErr: domain.ErrInvalidEmail},
		{name: "アクセント記号付きの文字", input: "lëarner@example.com", wantErr: domain.ErrInvalidEmail},
		{name: "ドメインに全角文字", input: "learner@例え.jp", wantErr: domain.ErrInvalidEmail},
		{name: "制御文字", input: "lea\x01rner@example.com", wantErr: domain.ErrInvalidEmail},
		{name: "表示名付き", input: "Learner <learner@example.com>", wantErr: domain.ErrInvalidEmail},
		{name: "長すぎる", input: strings.Repeat("a", 244) + "@example.com", wantErr: domain.ErrInvalidEmail},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewEmail(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewEmail(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.String() != tc.want {
				t.Errorf("NewEmail(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNewPassword(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "下限ちょうどの文字数", input: "12345678"},
		{name: "上限ちょうどのバイト数", input: strings.Repeat("a", 72)},
		{name: "下限に満たない文字数", input: "1234567", wantErr: domain.ErrPasswordTooShort},
		{name: "バイト数では足りるが文字数が足りない", input: "あいう", wantErr: domain.ErrPasswordTooShort},
		{name: "上限を超えるバイト数", input: strings.Repeat("a", 73), wantErr: domain.ErrPasswordTooLong},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewPassword(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewPassword() error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && got.Plain() != tc.input {
				t.Errorf("NewPassword().Plain() = %q, want %q", got.Plain(), tc.input)
			}
		})
	}
}
