package infrastructure

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain"
)

type StudyTimeQuery struct{}

type dailyMinutes struct {
	StudiedOn date.Date
	Minutes   int
}

func (StudyTimeQuery) SumMinutesByDay(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]domain.DailyStudyTime, error) {
	rows, err := db.Table("study_records").
		Select("studied_on").
		SelectRaw("sum(duration_minutes) as minutes").
		WhereEq("user_id", userID).
		WhereBetween("studied_on", date.Of(from), date.Of(to)).
		GroupBy("studied_on").
		OrderBy("studied_on").
		Get[dailyMinutes](ctx)
	if err != nil {
		return nil, fmt.Errorf("sum study minutes by day: %w", err)
	}

	times := make([]domain.DailyStudyTime, 0, len(rows))
	for _, row := range rows {
		times = append(times, domain.DailyStudyTime{Date: row.StudiedOn.In(time.UTC), Minutes: row.Minutes})
	}

	return times, nil
}
