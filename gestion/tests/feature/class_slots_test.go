package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestAOneOffClassCanBeAddedOutsideTheWeeklyTemplate(t *testing.T) {
	client, _ := newBox(t)
	classType := client.Create(factories.ClassType)
	day := date.Of(time.Now()).AddDays(3)

	client.Post("/cours", url.Values{
		"class_type_id": {fmt.Sprint(classType.ID)}, "date": {day.Format("2006-01-02")}, "start_time": {"10:00"},
		"duration_min": {"90"}, "capacity": {"30"}, "title": {"Open WOD spécial"},
	})

	client.AssertDatabaseHas("classes", db.Values{"title": "Open WOD spécial", "capacity": 30, "template_id": nil})
}

func TestChangingOneClassOfTheCycleSurvivesTheNextGeneration(t *testing.T) {
	client, _ := newBox(t)
	classType := client.Create(factories.ClassType)
	slot := models.ScheduleTemplate{ClassTypeID: classType.ID, Weekday: 4, StartTime: "18:00", DurationMin: 60, Capacity: 14, Active: true}
	if err := model.Create(client.Context(), &slot); err != nil {
		t.Fatal(err)
	}
	monday := date.Of(date.StartOfWeek(time.Now())).AddDays(7)
	if _, err := actions.GenerateClasses(client.Context(), monday, 2); err != nil {
		t.Fatal(err)
	}
	classes, err := model.Query[models.Class]().WhereEq("template_id", slot.ID).OrderBy("starts_at").Get(client.Context())
	if err != nil || len(classes) != 2 {
		t.Fatalf("generated %d classes (%v), want 2", len(classes), err)
	}
	first := classes[0]

	// Only this Thursday: more spots, and moved to 19:00...
	client.Put(fmt.Sprintf("/cours/%d", first.ID), url.Values{
		"class_type_id": {fmt.Sprint(classType.ID)}, "date": {dateOf(first.StartsAt).Format("2006-01-02")},
		"start_time": {"19:00"}, "duration_min": {"60"}, "capacity": {"20"},
	})
	if _, err := actions.GenerateClasses(client.Context(), monday, 2); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("classes", 2)
	client.AssertDatabaseHas("classes", db.Values{"id": first.ID, "capacity": 20})
	client.AssertDatabaseHas("classes", db.Values{"id": classes[1].ID, "capacity": 14})
}
