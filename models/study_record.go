package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

type StudyRecord struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	CategoryID      uuid.UUID `json:"category_id"`
	Name            string    `json:"name"`
	StudiedOn       date.Date `json:"studied_on"`
	DurationMinutes int       `json:"duration_minutes"`
	Memo            *string   `json:"memo"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Category *Category `json:"category,omitzero" model:"belongs_to"`
}
