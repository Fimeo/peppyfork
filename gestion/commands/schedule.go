package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

// The scheduler reads times in UTC: 09:00 UTC is 10:00 in Paris in winter, 11:00 in summer...
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.GenerateClasses{Weeks: 4}).DailyAt("04:00").OnOneRunner()
	s.Job(jobs.ExpireSubscriptions{}).DailyAt("05:00").OnOneRunner()
	s.Job(jobs.CreateFollowUpTasks{}).DailyAt("05:15").OnOneRunner()
	s.Job(jobs.BillMemberships{}).DailyAt("05:30").OnOneRunner()
	s.Job(jobs.DebitDuePayments{}).DailyAt("06:00").OnOneRunner()
	s.Job(jobs.IssueMissingInvoices{}).DailyAt("03:30").OnOneRunner()
	s.Job(jobs.FollowUpFailedPayments{}).DailyAt("08:30").OnOneRunner()
	s.Job(jobs.RunReminders{}).DailyAt("09:00").OnOneRunner()
	s.Job(jobs.MarkMissedClasses{}).HourlyAt(10).OnOneRunner()
	s.Job(jobs.PurgePersonalData{}).DailyAt("02:40").OnOneRunner()
}
