package domain

import "uuid"

type Category struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}
