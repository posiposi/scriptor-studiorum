package domain

import (
	"time"
	"uuid"
)

type StudyRecord struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	CategoryID      uuid.UUID
	Name            string
	StudiedOn       time.Time
	DurationMinutes int
	Memo            string
}
