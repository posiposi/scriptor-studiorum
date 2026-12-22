package usecase

import (
	"context"
	"uuid"

	"app/domain"
)

type ownedStudyRecordFinder interface {
	FindForUser(ctx context.Context, userID, id uuid.UUID) (domain.StudyRecord, error)
}

type GetStudyRecord struct {
	studyRecords ownedStudyRecordFinder
}

func NewGetStudyRecord(studyRecords ownedStudyRecordFinder) *GetStudyRecord {
	return &GetStudyRecord{studyRecords: studyRecords}
}

func (g *GetStudyRecord) Execute(ctx context.Context, userID, id uuid.UUID) (domain.StudyRecord, error) {
	return g.studyRecords.FindForUser(ctx, userID, id)
}
