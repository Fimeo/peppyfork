package seeders

import (
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "demo", Run: demo, WithoutEvents: true},
	{Name: "performances", Run: performances, WithoutEvents: true},
	{Name: "media", Run: media, WithoutEvents: true},
	{Name: "followup", Run: followup, WithoutEvents: true},
	{Name: "journeys", Run: journeys, WithoutEvents: true},
}

// database sets up what every box needs: its email templates and reminder rules...
func database(ctx context.Context) error {
	return essentials(ctx)
}
