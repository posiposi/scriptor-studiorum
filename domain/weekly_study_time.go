package domain

import "time"

type WeeklyStudyTime struct {
	Start   time.Time
	End     time.Time
	Minutes int
}
