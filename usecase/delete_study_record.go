package usecase

import (
	"context"
	"uuid"
)

type ownedStudyRecordDeleter interface {
	DeleteForUser(ctx context.Context, userID, id uuid.UUID) error
}

type DeleteStudyRecord struct {
	studyRecords ownedStudyRecordDeleter
}

func NewDeleteStudyRecord(studyRecords ownedStudyRecordDeleter) *DeleteStudyRecord {
	return &DeleteStudyRecord{studyRecords: studyRecords}
}

func (d *DeleteStudyRecord) Execute(ctx context.Context, userID, id uuid.UUID) error {
	return d.studyRecords.DeleteForUser(ctx, userID, id)
}
