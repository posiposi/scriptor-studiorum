package usecase

import (
	"context"
	"time"
	"uuid"

	"app/domain"
)

type studyRecordUpdater interface {
	Update(ctx context.Context, record domain.StudyRecord) error
}

type UpdateStudyRecordInput struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	CategoryID      uuid.UUID
	Name            string
	StudiedOn       time.Time
	DurationMinutes int
	Memo            string
}

type UpdateStudyRecord struct {
	finder     ownedStudyRecordFinder
	updater    studyRecordUpdater
	categories categoryLister
	clock      clock
}

func NewUpdateStudyRecord(finder ownedStudyRecordFinder, updater studyRecordUpdater, categories categoryLister, clock clock) *UpdateStudyRecord {
	return &UpdateStudyRecord{finder: finder, updater: updater, categories: categories, clock: clock}
}

func (u *UpdateStudyRecord) Execute(ctx context.Context, input UpdateStudyRecordInput) error {
	name, err := domain.NewStudyRecordName(input.Name)
	if err != nil {
		return err
	}
	studiedOn, err := domain.NewStudyDate(input.StudiedOn, u.clock.Now(ctx))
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

	record, err := u.finder.FindForUser(ctx, input.UserID, input.ID)
	if err != nil {
		return err
	}

	categories, err := u.categories.ListByUser(ctx, input.UserID)
	if err != nil {
		return err
	}
	if !categories.Contains(input.CategoryID) {
		return domain.ErrCategoryNotFound
	}

	record.CategoryID = input.CategoryID
	record.Name = name
	record.StudiedOn = studiedOn
	record.Duration = duration
	record.Memo = memo

	return u.updater.Update(ctx, record)
}
