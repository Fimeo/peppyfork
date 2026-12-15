package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/feature"

	"app/features"
	"app/models"
	"app/tenancy"
)

// ListFeatures shows which optional features the box has on.
type ListFeatures struct{ box string }

func (*ListFeatures) Name() string { return "features" }
func (*ListFeatures) Description() string {
	return "Liste les fonctionnalités optionnelles de la box, allumées ou non"
}

func (l *ListFeatures) Flags(flags *flag.FlagSet) { boxFlag(flags, &l.box) }

func (l *ListFeatures) Run(ctx context.Context, c *console.Console) error {
	ctx, err := tenancy.Named(ctx, l.box)
	if err != nil {
		return err
	}
	rows := [][]string{}
	for _, info := range features.Catalogue {
		on, err := features.On(ctx, info.Flag)
		if err != nil {
			return err
		}
		state := c.Paint(console.Muted, "off")
		if on {
			state = c.Paint(console.Success, "on")
		}
		rows = append(rows, []string{info.Flag.Name(), state, info.Label})
	}
	c.Table([]string{"Nom", "État", "Fonctionnalité"}, rows)
	return nil
}

// EnableFeatures turns optional features on for the box.
type EnableFeatures struct {
	all bool
	box string
}

func (*EnableFeatures) Name() string { return "features:on" }
func (*EnableFeatures) Description() string {
	return "Allume des fonctionnalités optionnelles pour la box"
}
func (e *EnableFeatures) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&e.all, "all", false, "Allume toutes les fonctionnalités")
	boxFlag(flags, &e.box)
}
func (*EnableFeatures) Arguments() []laravel.Argument { return featureArguments() }

func (e *EnableFeatures) Run(ctx context.Context, c *console.Console) error {
	ctx, err := tenancy.Named(ctx, e.box)
	if err != nil {
		return err
	}
	return switchFeatures(ctx, c, e.all, true)
}

// DisableFeatures turns optional features off for the box.
type DisableFeatures struct {
	all bool
	box string
}

func (*DisableFeatures) Name() string { return "features:off" }
func (*DisableFeatures) Description() string {
	return "Éteint des fonctionnalités optionnelles pour la box"
}
func (d *DisableFeatures) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&d.all, "all", false, "Éteint toutes les fonctionnalités : il ne reste que la base")
	boxFlag(flags, &d.box)
}
func (*DisableFeatures) Arguments() []laravel.Argument { return featureArguments() }

func (d *DisableFeatures) Run(ctx context.Context, c *console.Console) error {
	ctx, err := tenancy.Named(ctx, d.box)
	if err != nil {
		return err
	}
	return switchFeatures(ctx, c, d.all, false)
}

func boxFlag(flags *flag.FlagSet, box *string) {
	flags.StringVar(box, "box", "", "La box, par son slug (la première par défaut)")
}

func featureArguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NOM", Description: "Les fonctionnalités, par leur nom (voir la commande features)", Many: true}}
}

func switchFeatures(ctx context.Context, c *console.Console, all, on bool) error {
	flags, err := chosenFeatures(c.Args, all)
	if err != nil {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	scope := feature.For(&box)
	for _, flag := range flags {
		if on {
			err = scope.Activate(ctx, flag)
		} else {
			err = scope.Deactivate(ctx, flag)
		}
		if err != nil {
			return err
		}
		c.Successf("%s : %s", flag.Name(), map[bool]string{true: "on", false: "off"}[on])
	}
	return nil
}

func chosenFeatures(names []string, all bool) ([]features.Flag, error) {
	chosen := []features.Flag{}
	if all {
		for _, info := range features.Catalogue {
			chosen = append(chosen, info.Flag)
		}
		return chosen, nil
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("nomme au moins une fonctionnalité, ou passe --all")
	}
	for _, name := range names {
		info, found := features.Find(name)
		chosen = append(chosen, info.Flag)
		if !found {
			known := []string{}
			for _, info := range features.Catalogue {
				known = append(known, info.Flag.Name())
			}
			return nil, fmt.Errorf("fonctionnalité inconnue : %s (connues : %s)", name, strings.Join(known, ", "))
		}
	}
	return chosen, nil
}
