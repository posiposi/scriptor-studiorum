package infrastructure

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/domain"
	"app/models"
)

type StudyRecordRepository struct{}

func (StudyRecordRepository) Save(ctx context.Context, studyRecord domain.StudyRecord) error {
	record := models.StudyRecord{
		UserID:          studyRecord.UserID,
		CategoryID:      studyRecord.CategoryID,
		Name:            studyRecord.Name.String(),
		StudiedOn:       date.Of(studyRecord.StudiedOn.Time()),
		DurationMinutes: studyRecord.Duration.Minutes(),
		Memo:            nullableMemo(studyRecord.Memo),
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
		studyRecords = append(studyRecords, toDomainStudyRecord(record))
	}

	return studyRecords, total, nil
}

func (StudyRecordRepository) FindForUser(ctx context.Context, userID, id uuid.UUID) (domain.StudyRecord, error) {
	record, err := model.Query[models.StudyRecord]().Where("id", "=", id).Where("user_id", "=", userID).First(ctx)
	if db.IsNotFound(err) {
		return domain.StudyRecord{}, domain.ErrStudyRecordNotFound
	}
	if err != nil {
		return domain.StudyRecord{}, fmt.Errorf("find study record: %w", err)
	}

	return toDomainStudyRecord(record), nil
}

func (StudyRecordRepository) Update(ctx context.Context, studyRecord domain.StudyRecord) error {
	_, err := model.Query[models.StudyRecord]().
		Where("id", "=", studyRecord.ID).
		Where("user_id", "=", studyRecord.UserID).
		Update(ctx, db.Values{
			"category_id":      studyRecord.CategoryID,
			"name":             studyRecord.Name.String(),
			"studied_on":       date.Of(studyRecord.StudiedOn.Time()),
			"duration_minutes": studyRecord.Duration.Minutes(),
			"memo":             nullableMemo(studyRecord.Memo),
		})
	if err != nil {
		return fmt.Errorf("update study record: %w", err)
	}

	return nil
}

func (StudyRecordRepository) DeleteForUser(ctx context.Context, userID, id uuid.UUID) error {
	deleted, err := model.Query[models.StudyRecord]().Where("id", "=", id).Where("user_id", "=", userID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("delete study record: %w", err)
	}
	if deleted == 0 {
		return domain.ErrStudyRecordNotFound
	}

	return nil
}

func toDomainStudyRecord(record models.StudyRecord) domain.StudyRecord {
	var memo string
	if record.Memo != nil {
		memo = *record.Memo
	}

	return domain.StudyRecord{
		ID:         record.ID,
		UserID:     record.UserID,
		CategoryID: record.CategoryID,
		Name:       domain.RestoreStudyRecordName(record.Name),
		StudiedOn:  domain.RestoreStudyDate(record.StudiedOn.In(time.UTC)),
		Duration:   domain.RestoreStudyDuration(record.DurationMinutes),
		Memo:       domain.RestoreStudyMemo(memo),
	}
}

func nullableMemo(memo domain.StudyMemo) *string {
	if s := memo.String(); s != "" {
		return &s
	}

	return nil
}
