package usecase

import (
	"context"
	"time"
	"uuid"

	"app/domain"
)

type dailyStudyTimeSummer interface {
	SumMinutesByDay(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]domain.DailyStudyTime, error)
}

type SummarizeStudyTimeInput struct {
	UserID uuid.UUID
	Unit   domain.StudyPeriodUnit
	Day    *time.Time
}

type SummarizeStudyTimeOutput struct {
	Period       domain.StudyPeriod
	Days         domain.DailyStudyTimes
	Weeks        []domain.WeeklyStudyTime
	TotalMinutes int
	HasNext      bool
}

type SummarizeStudyTime struct {
	studyTimes dailyStudyTimeSummer
	clock      clock
}

func NewSummarizeStudyTime(studyTimes dailyStudyTimeSummer, clock clock) *SummarizeStudyTime {
	return &SummarizeStudyTime{studyTimes: studyTimes, clock: clock}
}

func (s *SummarizeStudyTime) Execute(ctx context.Context, input SummarizeStudyTimeInput) (SummarizeStudyTimeOutput, error) {
	today := domain.TodayInJapan(s.clock.Now(ctx))
	day := today
	if input.Day != nil && !input.Day.After(today) {
		day = *input.Day
	}

	period := domain.NewStudyPeriod(input.Unit, day)
	recorded, err := s.studyTimes.SumMinutesByDay(ctx, input.UserID, period.Start(), period.End())
	if err != nil {
		return SummarizeStudyTimeOutput{}, err
	}

	days := domain.NewDailyStudyTimes(period, recorded)
	output := SummarizeStudyTimeOutput{
		Period:       period,
		Days:         days,
		TotalMinutes: days.TotalMinutes(),
		HasNext:      !period.Contains(today),
	}
	if input.Unit == domain.StudyPeriodMonth {
		output.Weeks = days.ByWeek()
	}

	return output, nil
}
