package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeDailyStudyTimeSummer struct {
	times     []domain.DailyStudyTime
	err       error
	gotUserID uuid.UUID
	gotFrom   time.Time
	gotTo     time.Time
}

func (f *fakeDailyStudyTimeSummer) SumMinutesByDay(_ context.Context, userID uuid.UUID, from, to time.Time) ([]domain.DailyStudyTime, error) {
	f.gotUserID = userID
	f.gotFrom = from
	f.gotTo = to
	if f.err != nil {
		return nil, f.err
	}

	return f.times, nil
}

func date(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func dailyStudyTimes(from, to time.Time, minutes map[time.Time]int) domain.DailyStudyTimes {
	var times domain.DailyStudyTimes
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		times = append(times, domain.DailyStudyTime{Date: d, Minutes: minutes[d]})
	}

	return times
}

func TestSummarizeStudyTime(t *testing.T) {
	errSum := errors.New("sum failed")
	userID := uuid.NewV7()
	defaultNow := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	ptr := func(t time.Time) *time.Time { return &t }
	week := func(start, end time.Time, minutes int) domain.WeeklyStudyTime {
		return domain.WeeklyStudyTime{Start: start, End: end, Minutes: minutes}
	}
	decemberWeeks := func(minutes ...int) []domain.WeeklyStudyTime {
		return []domain.WeeklyStudyTime{
			week(date(2026, 12, 1), date(2026, 12, 6), minutes[0]),
			week(date(2026, 12, 7), date(2026, 12, 13), minutes[1]),
			week(date(2026, 12, 14), date(2026, 12, 20), minutes[2]),
			week(date(2026, 12, 21), date(2026, 12, 27), minutes[3]),
			week(date(2026, 12, 28), date(2026, 12, 31), minutes[4]),
		}
	}

	testCases := []struct {
		name        string
		now         time.Time
		unit        domain.StudyPeriodUnit
		day         *time.Time
		times       []domain.DailyStudyTime
		err         error
		wantStart   time.Time
		wantEnd     time.Time
		wantDays    domain.DailyStudyTimes
		wantWeeks   []domain.WeeklyStudyTime
		wantTotal   int
		wantHasNext bool
		wantErr     error
	}{
		{
			name:      "週間で Day が nil なら日本時間の今週",
			now:       defaultNow,
			unit:      domain.StudyPeriodWeek,
			times:     []domain.DailyStudyTime{{Date: date(2026, 12, 21), Minutes: 60}, {Date: date(2026, 12, 23), Minutes: 45}},
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantDays:  dailyStudyTimes(date(2026, 12, 21), date(2026, 12, 27), map[time.Time]int{date(2026, 12, 21): 60, date(2026, 12, 23): 45}),
			wantTotal: 105,
		},
		{
			name:      "日本時間で日付が変わった直後は新しい週",
			now:       time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC),
			unit:      domain.StudyPeriodWeek,
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantDays:  dailyStudyTimes(date(2026, 12, 21), date(2026, 12, 27), nil),
		},
		{
			name:      "日本時間で日付が変わる直前は前の週",
			now:       time.Date(2026, 12, 20, 14, 59, 59, 0, time.UTC),
			unit:      domain.StudyPeriodWeek,
			wantStart: date(2026, 12, 14),
			wantEnd:   date(2026, 12, 20),
			wantDays:  dailyStudyTimes(date(2026, 12, 14), date(2026, 12, 20), nil),
		},
		{
			name:        "過去の週",
			now:         defaultNow,
			unit:        domain.StudyPeriodWeek,
			day:         ptr(date(2026, 12, 10)),
			times:       []domain.DailyStudyTime{{Date: date(2026, 12, 7), Minutes: 30}},
			wantStart:   date(2026, 12, 7),
			wantEnd:     date(2026, 12, 13),
			wantDays:    dailyStudyTimes(date(2026, 12, 7), date(2026, 12, 13), map[time.Time]int{date(2026, 12, 7): 30}),
			wantTotal:   30,
			wantHasNext: true,
		},
		{
			name:      "未来の日付は今日に寄せる",
			now:       defaultNow,
			unit:      domain.StudyPeriodWeek,
			day:       ptr(date(2027, 1, 5)),
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantDays:  dailyStudyTimes(date(2026, 12, 21), date(2026, 12, 27), nil),
		},
		{
			name:      "日本時間の明日は今日に寄せる（週）",
			now:       time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC),
			unit:      domain.StudyPeriodWeek,
			day:       ptr(date(2026, 12, 28)),
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantDays:  dailyStudyTimes(date(2026, 12, 21), date(2026, 12, 27), nil),
		},
		{
			name:      "日本時間の今日は未来として扱わない",
			now:       time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC),
			unit:      domain.StudyPeriodWeek,
			day:       ptr(date(2026, 12, 28)),
			wantStart: date(2026, 12, 28),
			wantEnd:   date(2027, 1, 3),
			wantDays:  dailyStudyTimes(date(2026, 12, 28), date(2027, 1, 3), nil),
		},
		{
			name:      "月間で Day が nil なら今月と週ごとの区間",
			now:       defaultNow,
			unit:      domain.StudyPeriodMonth,
			times:     []domain.DailyStudyTime{{Date: date(2026, 12, 1), Minutes: 60}, {Date: date(2026, 12, 7), Minutes: 45}},
			wantStart: date(2026, 12, 1),
			wantEnd:   date(2026, 12, 31),
			wantDays:  dailyStudyTimes(date(2026, 12, 1), date(2026, 12, 31), map[time.Time]int{date(2026, 12, 1): 60, date(2026, 12, 7): 45}),
			wantWeeks: decemberWeeks(60, 45, 0, 0, 0),
			wantTotal: 105,
		},
		{
			name:      "過去の月",
			now:       defaultNow,
			unit:      domain.StudyPeriodMonth,
			day:       ptr(date(2026, 11, 15)),
			times:     []domain.DailyStudyTime{{Date: date(2026, 11, 30), Minutes: 20}},
			wantStart: date(2026, 11, 1),
			wantEnd:   date(2026, 11, 30),
			wantDays:  dailyStudyTimes(date(2026, 11, 1), date(2026, 11, 30), map[time.Time]int{date(2026, 11, 30): 20}),
			wantWeeks: []domain.WeeklyStudyTime{
				week(date(2026, 11, 1), date(2026, 11, 1), 0),
				week(date(2026, 11, 2), date(2026, 11, 8), 0),
				week(date(2026, 11, 9), date(2026, 11, 15), 0),
				week(date(2026, 11, 16), date(2026, 11, 22), 0),
				week(date(2026, 11, 23), date(2026, 11, 29), 0),
				week(date(2026, 11, 30), date(2026, 11, 30), 20),
			},
			wantTotal:   20,
			wantHasNext: true,
		},
		{
			name:      "未来の月は今月に寄せる",
			now:       defaultNow,
			unit:      domain.StudyPeriodMonth,
			day:       ptr(date(2027, 2, 1)),
			wantStart: date(2026, 12, 1),
			wantEnd:   date(2026, 12, 31),
			wantDays:  dailyStudyTimes(date(2026, 12, 1), date(2026, 12, 31), nil),
			wantWeeks: decemberWeeks(0, 0, 0, 0, 0),
		},
		{
			name:      "日本時間の明日は今日に寄せる（月）",
			now:       time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			unit:      domain.StudyPeriodMonth,
			day:       ptr(date(2027, 1, 1)),
			wantStart: date(2026, 12, 1),
			wantEnd:   date(2026, 12, 31),
			wantDays:  dailyStudyTimes(date(2026, 12, 1), date(2026, 12, 31), nil),
			wantWeeks: decemberWeeks(0, 0, 0, 0, 0),
		},
		{
			name:      "記録がない",
			now:       defaultNow,
			unit:      domain.StudyPeriodWeek,
			times:     []domain.DailyStudyTime{},
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantDays:  dailyStudyTimes(date(2026, 12, 21), date(2026, 12, 27), nil),
		},
		{
			name:      "集計に失敗したらエラーをそのまま返す",
			now:       defaultNow,
			unit:      domain.StudyPeriodWeek,
			err:       errSum,
			wantStart: date(2026, 12, 21),
			wantEnd:   date(2026, 12, 27),
			wantErr:   errSum,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			summer := &fakeDailyStudyTimeSummer{times: tc.times, err: tc.err}
			summarize := usecase.NewSummarizeStudyTime(summer, fixedClock{now: tc.now})

			got, err := summarize.Execute(context.Background(), usecase.SummarizeStudyTimeInput{UserID: userID, Unit: tc.unit, Day: tc.day})

			if summer.gotUserID != userID {
				t.Errorf("SumMinutesByDay userID = %v, want %v", summer.gotUserID, userID)
			}
			if !summer.gotFrom.Equal(tc.wantStart) || !summer.gotTo.Equal(tc.wantEnd) {
				t.Errorf("SumMinutesByDay from, to = %v, %v, want %v, %v", summer.gotFrom, summer.gotTo, tc.wantStart, tc.wantEnd)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if got.Period.Unit() != tc.unit || !got.Period.Start().Equal(tc.wantStart) || !got.Period.End().Equal(tc.wantEnd) {
				t.Errorf("Period = %v %v〜%v, want %v %v〜%v", got.Period.Unit(), got.Period.Start(), got.Period.End(), tc.unit, tc.wantStart, tc.wantEnd)
			}
			if !reflect.DeepEqual(got.Days, tc.wantDays) {
				t.Errorf("Days = %v, want %v", got.Days, tc.wantDays)
			}
			if !reflect.DeepEqual(got.Weeks, tc.wantWeeks) {
				t.Errorf("Weeks = %v, want %v", got.Weeks, tc.wantWeeks)
			}
			if got.TotalMinutes != tc.wantTotal {
				t.Errorf("TotalMinutes = %d, want %d", got.TotalMinutes, tc.wantTotal)
			}
			if got.HasNext != tc.wantHasNext {
				t.Errorf("HasNext = %v, want %v", got.HasNext, tc.wantHasNext)
			}
		})
	}
}
