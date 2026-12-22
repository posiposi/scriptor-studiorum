package usecase

import (
	"context"
	"fmt"
	"uuid"

	"app/domain"
)

type studyRecordLister interface {
	ListByUser(ctx context.Context, userID uuid.UUID, offset, limit int) ([]domain.StudyRecord, int, error)
}

type ListStudyRecordsInput struct {
	UserID uuid.UUID
	Offset int
	Limit  int
}

type StudyRecordSummary struct {
	Record       domain.StudyRecord
	CategoryName domain.CategoryName
}

type ListStudyRecordsOutput struct {
	Records []StudyRecordSummary
	Total   int
}

type ListStudyRecords struct {
	studyRecords studyRecordLister
	categories   categoryLister
}

func NewListStudyRecords(studyRecords studyRecordLister, categories categoryLister) *ListStudyRecords {
	return &ListStudyRecords{studyRecords: studyRecords, categories: categories}
}

func (l *ListStudyRecords) Execute(ctx context.Context, input ListStudyRecordsInput) (ListStudyRecordsOutput, error) {
	records, total, err := l.studyRecords.ListByUser(ctx, input.UserID, input.Offset, input.Limit)
	if err != nil {
		return ListStudyRecordsOutput{}, err
	}
	if len(records) == 0 {
		return ListStudyRecordsOutput{Records: []StudyRecordSummary{}, Total: total}, nil
	}

	categories, err := l.categories.ListByUser(ctx, input.UserID)
	if err != nil {
		return ListStudyRecordsOutput{}, err
	}
	categoryNames := make(map[uuid.UUID]domain.CategoryName, len(categories))
	for _, category := range categories {
		categoryNames[category.ID] = category.Name
	}

	summaries := make([]StudyRecordSummary, 0, len(records))
	for _, record := range records {
		name, ok := categoryNames[record.CategoryID]
		if !ok {
			return ListStudyRecordsOutput{}, fmt.Errorf("category %v of study record %v not found", record.CategoryID, record.ID)
		}
		summaries = append(summaries, StudyRecordSummary{Record: record, CategoryName: name})
	}

	return ListStudyRecordsOutput{Records: summaries, Total: total}, nil
}
