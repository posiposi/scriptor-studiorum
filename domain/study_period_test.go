package domain_test

import (
	"testing"
	"time"

	"app/domain"
)

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func TestNewStudyPeriod(t *testing.T) {
	testCases := []struct {
		name      string
		unit      domain.StudyPeriodUnit
		day       time.Time
		wantStart time.Time
		wantEnd   time.Time
	}{
		{name: "月曜から作った週", unit: domain.StudyPeriodWeek, day: day(2026, 12, 21), wantStart: day(2026, 12, 21), wantEnd: day(2026, 12, 27)},
		{name: "水曜から作った週", unit: domain.StudyPeriodWeek, day: day(2026, 12, 23), wantStart: day(2026, 12, 21), wantEnd: day(2026, 12, 27)},
		{name: "日曜から作った週", unit: domain.StudyPeriodWeek, day: day(2026, 12, 27), wantStart: day(2026, 12, 21), wantEnd: day(2026, 12, 27)},
		{name: "年をまたぐ週（年末側から）", unit: domain.StudyPeriodWeek, day: day(2026, 12, 31), wantStart: day(2026, 12, 28), wantEnd: day(2027, 1, 3)},
		{name: "年をまたぐ週（年始側から）", unit: domain.StudyPeriodWeek, day: day(2027, 1, 3), wantStart: day(2026, 12, 28), wantEnd: day(2027, 1, 3)},
		{name: "31日の月", unit: domain.StudyPeriodMonth, day: day(2026, 12, 15), wantStart: day(2026, 12, 1), wantEnd: day(2026, 12, 31)},
		{name: "30日の月の末日から", unit: domain.StudyPeriodMonth, day: day(2026, 11, 30), wantStart: day(2026, 11, 1), wantEnd: day(2026, 11, 30)},
		{name: "平年の2月（28日）", unit: domain.StudyPeriodMonth, day: day(2027, 2, 10), wantStart: day(2027, 2, 1), wantEnd: day(2027, 2, 28)},
		{name: "うるう年の2月（29日）", unit: domain.StudyPeriodMonth, day: day(2028, 2, 29), wantStart: day(2028, 2, 1), wantEnd: day(2028, 2, 29)},
		{name: "時刻を切り捨てる", unit: domain.StudyPeriodWeek, day: time.Date(2026, 12, 23, 23, 59, 0, 0, time.UTC), wantStart: day(2026, 12, 21), wantEnd: day(2026, 12, 27)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.NewStudyPeriod(tc.unit, tc.day)

			if got.Unit() != tc.unit {
				t.Errorf("Unit() = %v, want %v", got.Unit(), tc.unit)
			}
			if !got.Start().Equal(tc.wantStart) {
				t.Errorf("Start() = %v, want %v", got.Start(), tc.wantStart)
			}
			if !got.End().Equal(tc.wantEnd) {
				t.Errorf("End() = %v, want %v", got.End(), tc.wantEnd)
			}
		})
	}
}

func TestStudyPeriodPreviousNext(t *testing.T) {
	type span struct {
		start, end time.Time
	}

	testCases := []struct {
		name         string
		period       domain.StudyPeriod
		wantPrevious span
		wantNext     span
	}{
		{
			name:         "週",
			period:       domain.NewStudyPeriod(domain.StudyPeriodWeek, day(2026, 12, 21)),
			wantPrevious: span{day(2026, 12, 14), day(2026, 12, 20)},
			wantNext:     span{day(2026, 12, 28), day(2027, 1, 3)},
		},
		{
			name:         "年をまたぐ週",
			period:       domain.NewStudyPeriod(domain.StudyPeriodWeek, day(2027, 1, 4)),
			wantPrevious: span{day(2026, 12, 28), day(2027, 1, 3)},
			wantNext:     span{day(2027, 1, 11), day(2027, 1, 17)},
		},
		{
			name:         "月",
			period:       domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2026, 12, 1)),
			wantPrevious: span{day(2026, 11, 1), day(2026, 11, 30)},
			wantNext:     span{day(2027, 1, 1), day(2027, 1, 31)},
		},
		{
			name:         "31日の月の前が2月",
			period:       domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2027, 3, 1)),
			wantPrevious: span{day(2027, 2, 1), day(2027, 2, 28)},
			wantNext:     span{day(2027, 4, 1), day(2027, 4, 30)},
		},
		{
			name:         "年をまたぐ月",
			period:       domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2027, 1, 1)),
			wantPrevious: span{day(2026, 12, 1), day(2026, 12, 31)},
			wantNext:     span{day(2027, 2, 1), day(2027, 2, 28)},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, c := range []struct {
				label string
				got   domain.StudyPeriod
				want  span
			}{
				{label: "Previous()", got: tc.period.Previous(), want: tc.wantPrevious},
				{label: "Next()", got: tc.period.Next(), want: tc.wantNext},
			} {
				if c.got.Unit() != tc.period.Unit() {
					t.Errorf("%s.Unit() = %v, want %v", c.label, c.got.Unit(), tc.period.Unit())
				}
				if !c.got.Start().Equal(c.want.start) || !c.got.End().Equal(c.want.end) {
					t.Errorf("%s = %v〜%v, want %v〜%v", c.label, c.got.Start(), c.got.End(), c.want.start, c.want.end)
				}
			}
		})
	}
}

func TestStudyPeriodDays(t *testing.T) {
	testCases := []struct {
		name      string
		period    domain.StudyPeriod
		wantLen   int
		wantFirst time.Time
		wantLast  time.Time
	}{
		{name: "週", period: domain.NewStudyPeriod(domain.StudyPeriodWeek, day(2026, 12, 21)), wantLen: 7, wantFirst: day(2026, 12, 21), wantLast: day(2026, 12, 27)},
		{name: "31日の月", period: domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2026, 12, 1)), wantLen: 31, wantFirst: day(2026, 12, 1), wantLast: day(2026, 12, 31)},
		{name: "平年の2月", period: domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2027, 2, 1)), wantLen: 28, wantFirst: day(2027, 2, 1), wantLast: day(2027, 2, 28)},
		{name: "うるう年の2月", period: domain.NewStudyPeriod(domain.StudyPeriodMonth, day(2028, 2, 1)), wantLen: 29, wantFirst: day(2028, 2, 1), wantLast: day(2028, 2, 29)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.period.Days()

			if len(got) != tc.wantLen {
				t.Fatalf("len(Days()) = %d, want %d", len(got), tc.wantLen)
			}
			if !got[0].Equal(tc.wantFirst) {
				t.Errorf("Days()[0] = %v, want %v", got[0], tc.wantFirst)
			}
			if !got[len(got)-1].Equal(tc.wantLast) {
				t.Errorf("Days()[last] = %v, want %v", got[len(got)-1], tc.wantLast)
			}
			for i := 1; i < len(got); i++ {
				if !got[i].Equal(got[i-1].AddDate(0, 0, 1)) {
					t.Errorf("Days()[%d] = %v, want the day after %v", i, got[i], got[i-1])
				}
			}
		})
	}
}

func TestStudyPeriodContains(t *testing.T) {
	period := domain.NewStudyPeriod(domain.StudyPeriodWeek, day(2026, 12, 21))

	testCases := []struct {
		name string
		day  time.Time
		want bool
	}{
		{name: "初日の前日", day: day(2026, 12, 20), want: false},
		{name: "初日", day: day(2026, 12, 21), want: true},
		{name: "最終日", day: day(2026, 12, 27), want: true},
		{name: "最終日の翌日", day: day(2026, 12, 28), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := period.Contains(tc.day); got != tc.want {
				t.Errorf("Contains(%v) = %v, want %v", tc.day, got, tc.want)
			}
		})
	}
}
