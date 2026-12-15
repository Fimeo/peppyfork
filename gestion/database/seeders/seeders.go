package seeders

import (
	"context"
	"os"

	laravel "go.laravel.com"

	"app/tenancy"
)

// The seeders fill one box: the first one, unless SEED_BOX names another by its slug.
var All = []laravel.Seeder{
	{Name: "database", Run: inBox(database), WithoutEvents: true},
	{Name: "demo", Run: inBox(demo), WithoutEvents: true},
	{Name: "performances", Run: inBox(performances), WithoutEvents: true},
	{Name: "media", Run: inBox(media), WithoutEvents: true},
	{Name: "followup", Run: inBox(followup), WithoutEvents: true},
	{Name: "journeys", Run: inBox(journeys), WithoutEvents: true},
}

func inBox(seed func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		ctx, err := tenancy.Named(ctx, os.Getenv("SEED_BOX"))
		if err != nil {
			return err
		}
		return seed(ctx)
	}
}

// database sets up what every box needs: its email templates and reminder rules...
func database(ctx context.Context) error {
	return essentials(ctx)
}

func boxID(ctx context.Context) int64 {
	id, _ := tenancy.ID(ctx)
	return id
}
