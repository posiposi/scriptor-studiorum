package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

type studyTimeQuery struct {
	Period string     `json:"period"`
	Date   *date.Date `json:"date"`
}

func (q *studyTimeQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Period, rule.In(string(domain.StudyPeriodWeek), string(domain.StudyPeriodMonth))),
	)
}

type studyTime struct {
	Period       domain.StudyPeriodUnit `json:"period"`
	Start        string                 `json:"start"`
	End          string                 `json:"end"`
	Previous     string                 `json:"previous"`
	Next         *string                `json:"next"`
	TotalMinutes int                    `json:"total_minutes"`
	Days         []dailyStudyTime       `json:"days,omitempty"`
	Weeks        []weeklyStudyTime      `json:"weeks,omitempty"`
}

type dailyStudyTime struct {
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
}

type weeklyStudyTime struct {
	Start   string `json:"start"`
	End     string `json:"end"`
	Minutes int    `json:"minutes"`
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "ダッシュボード"})

	query, err := r.Query[studyTimeQuery]()
	if err != nil {
		return web.Fail(err)
	}
	input := usecase.SummarizeStudyTimeInput{UserID: models.CurrentUser(r).ID, Unit: domain.StudyPeriodWeek}
	if query.Period != "" {
		input.Unit = domain.StudyPeriodUnit(query.Period)
	}
	if query.Date != nil {
		day := query.Date.In(time.UTC)
		input.Day = &day
	}

	summary, err := services.From(r).SummarizeStudyTime.Execute(r, input)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"studyTime": toStudyTime(summary),
	})
}

func toStudyTime(summary usecase.SummarizeStudyTimeOutput) studyTime {
	period := summary.Period
	props := studyTime{
		Period:       period.Unit(),
		Start:        formatDate(period.Start()),
		End:          formatDate(period.End()),
		Previous:     formatDate(period.Previous().Start()),
		TotalMinutes: summary.TotalMinutes,
	}
	if summary.HasNext {
		next := formatDate(period.Next().Start())
		props.Next = &next
	}

	if period.Unit() == domain.StudyPeriodMonth {
		for _, w := range summary.Weeks {
			props.Weeks = append(props.Weeks, weeklyStudyTime{Start: formatDate(w.Start), End: formatDate(w.End), Minutes: w.Minutes})
		}
		return props
	}

	for _, d := range summary.Days {
		props.Days = append(props.Days, dailyStudyTime{Date: formatDate(d.Date), Minutes: d.Minutes})
	}

	return props
}

func formatDate(t time.Time) string {
	return t.Format(time.DateOnly)
}
