package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"app/domain"
)

func TestNewStudyRecordName(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "そのまま使う", input: "A Tour of Go", want: "A Tour of Go"},
		{name: "前後の空白を取り除く", input: "\u3000 A Tour of Go ", want: "A Tour of Go"},
		{name: "半角カナは変えない", input: "ｶﾞｲﾄﾞ", want: "ｶﾞｲﾄﾞ"},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 100), want: strings.Repeat("あ", 100)},
		{name: "空", input: "", wantErr: domain.ErrStudyRecordNameRequired},
		{name: "空白のみ", input: " \u3000 ", wantErr: domain.ErrStudyRecordNameRequired},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 101), wantErr: domain.ErrStudyRecordNameTooLong},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewStudyRecordName(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewStudyRecordName(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.String() != tc.want {
				t.Errorf("NewStudyRecordName(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNewStudyDate(t *testing.T) {
	// 日本時間では 2026-12-22 00:00
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)

	testCases := []struct {
		name    string
		input   time.Time
		want    time.Time
		wantErr error
	}{
		{name: "日本時間の今日", input: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC), want: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)},
		{name: "過去の日付", input: time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC), want: time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC)},
		{name: "時刻を切り捨てる", input: time.Date(2026, 12, 21, 23, 59, 0, 0, time.UTC), want: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
		{name: "下限の日付", input: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), want: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)},
		{name: "日本時間の明日", input: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), wantErr: domain.ErrStudyDateInFuture},
		{name: "下限より前の日付", input: time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC), wantErr: domain.ErrStudyDateTooOld},
		{name: "DB に保存できない日付", input: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), wantErr: domain.ErrStudyDateTooOld},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewStudyDate(tc.input, now)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewStudyDate(%v) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if !got.Time().Equal(tc.want) {
				t.Errorf("NewStudyDate(%v) = %v, want %v", tc.input, got.Time(), tc.want)
			}
		})
	}
}

func TestTodayInJapan(t *testing.T) {
	testCases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{name: "日本時間で日付が変わる直前", now: time.Date(2026, 12, 21, 14, 59, 59, 0, time.UTC), want: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
		{name: "日本時間で日付が変わった直後", now: time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC), want: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := domain.TodayInJapan(tc.now); !got.Equal(tc.want) {
				t.Errorf("TodayInJapan(%v) = %v, want %v", tc.now, got, tc.want)
			}
		})
	}
}

func TestNewStudyDuration(t *testing.T) {
	testCases := []struct {
		name    string
		input   int
		want    int
		wantErr error
	}{
		{name: "下限", input: 1, want: 1},
		{name: "上限", input: 1440, want: 1440},
		{name: "0分", input: 0, wantErr: domain.ErrStudyDurationOutOfRange},
		{name: "負の値", input: -1, wantErr: domain.ErrStudyDurationOutOfRange},
		{name: "上限を超える", input: 1441, wantErr: domain.ErrStudyDurationOutOfRange},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewStudyDuration(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewStudyDuration(%d) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.Minutes() != tc.want {
				t.Errorf("NewStudyDuration(%d) = %d, want %d", tc.input, got.Minutes(), tc.want)
			}
		})
	}
}

func TestNewStudyMemo(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{name: "そのまま使う", input: "並行処理まで\n次は select", want: "並行処理まで\n次は select"},
		{name: "前後の空白を取り除く", input: "\n 並行処理まで \u3000", want: "並行処理まで"},
		{name: "空", input: "", want: ""},
		{name: "空白のみは空", input: " \n\u3000", want: ""},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 2000), want: strings.Repeat("あ", 2000)},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 2001), wantErr: domain.ErrStudyMemoTooLong},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewStudyMemo(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("NewStudyMemo(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if got.String() != tc.want {
				t.Errorf("NewStudyMemo(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
