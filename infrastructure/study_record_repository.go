package infrastructure

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/domain"
	"app/models"
)

type StudyRecordRepository struct{}

func (StudyRecordRepository) Save(ctx context.Context, studyRecord domain.StudyRecord) error {
	var memo *string
	if s := studyRecord.Memo.String(); s != "" {
		memo = &s
	}
	record := models.StudyRecord{
		UserID:          studyRecord.UserID,
		CategoryID:      studyRecord.CategoryID,
		Name:            studyRecord.Name.String(),
		StudiedOn:       date.Of(studyRecord.StudiedOn.Time()),
		DurationMinutes: studyRecord.Duration.Minutes(),
		Memo:            memo,
	}

	if err := model.Create(ctx, &record); err != nil {
		return fmt.Errorf("save study record: %w", err)
	}

	return nil
}

func (StudyRecordRepository) ListByUser(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.StudyRecord, int, error) {
	total, err := model.Query[models.StudyRecord]().Where("user_id", "=", userID).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count study records: %w", err)
	}

	records, err := model.Query[models.StudyRecord]().
		Where("user_id", "=", userID).
		Latest("studied_on").
		Latest("id").
		Offset(offset).
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list study records: %w", err)
	}

	studyRecords := make([]domain.StudyRecord, 0, len(records))
	for _, record := range records {
		var memo string
		if record.Memo != nil {
			memo = *record.Memo
		}
		studyRecords = append(studyRecords, domain.StudyRecord{
			ID:         record.ID,
			UserID:     record.UserID,
			CategoryID: record.CategoryID,
			Name:       domain.RestoreStudyRecordName(record.Name),
			StudiedOn:  domain.RestoreStudyDate(record.StudiedOn.In(time.UTC)),
			Duration:   domain.RestoreStudyDuration(record.DurationMinutes),
			Memo:       domain.RestoreStudyMemo(memo),
		})
	}

	return studyRecords, total, nil
}
