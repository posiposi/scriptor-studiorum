package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var StudyRecord = factory.New(func(fake *factory.Faker) models.StudyRecord {
	return models.StudyRecord{
		Name:            fake.Word(),
		StudiedOn:       fake.PastDate(30 * 24 * time.Hour),
		DurationMinutes: fake.Number(1, 24*60),
	}
}).For("user", User).For("category", Category)
