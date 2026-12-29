package usecase

import (
	"context"
	"time"
	"uuid"

	"app/domain"
)

type studyRecordSaver interface {
	Save(ctx context.Context, record domain.StudyRecord) error
}

type clock interface {
	Now(ctx context.Context) time.Time
}

type CreateStudyRecordInput struct {
	UserID          uuid.UUID
	CategoryID      uuid.UUID
	Name            string
	StudiedOn       time.Time
	DurationMinutes int
	Memo            string
}

type CreateStudyRecord struct {
	studyRecords studyRecordSaver
	categories   categoryLister
	clock        clock
}

func NewCreateStudyRecord(studyRecords studyRecordSaver, categories categoryLister, clock clock) *CreateStudyRecord {
	return &CreateStudyRecord{studyRecords: studyRecords, categories: categories, clock: clock}
}

func (c *CreateStudyRecord) Execute(ctx context.Context, input CreateStudyRecordInput) error {
	name, err := domain.NewStudyRecordName(input.Name)
	if err != nil {
		return err
	}
	studiedOn, err := domain.NewStudyDate(input.StudiedOn, c.clock.Now(ctx))
	if err != nil {
		return err
	}
	duration, err := domain.NewStudyDuration(input.DurationMinutes)
	if err != nil {
		return err
	}
	memo, err := domain.NewStudyMemo(input.Memo)
	if err != nil {
		return err
	}

	categories, err := c.categories.ListByUser(ctx, input.UserID)
	if err != nil {
		return err
	}
	if !categories.Contains(input.CategoryID) {
		return domain.ErrCategoryNotFound
	}

	return c.studyRecords.Save(ctx, domain.StudyRecord{
		UserID:     input.UserID,
		CategoryID: input.CategoryID,
		Name:       name,
		StudiedOn:  studiedOn,
		Duration:   duration,
		Memo:       memo,
	})
}
