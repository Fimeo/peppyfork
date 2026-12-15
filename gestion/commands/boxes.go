package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ListBoxes shows the boxes the installation serves, with their address.
type ListBoxes struct{}

func (*ListBoxes) Name() string { return "boxes" }
func (*ListBoxes) Description() string {
	return "Liste les box servies, avec leur slug (leur sous-domaine)"
}

func (*ListBoxes) Run(ctx context.Context, c *console.Console) error {
	boxes, err := model.Query[models.BoxSettings]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	rows := [][]string{}
	for _, box := range boxes {
		rows = append(rows, []string{fmt.Sprint(box.ID), box.Slug, box.Name})
	}
	c.Table([]string{"ID", "Slug", "Nom"}, rows)
	return nil
}

// CreateBox opens a new box and its owner's account.
type CreateBox struct {
	slug, email, firstName, lastName string
}

func (*CreateBox) Name() string { return "box:create" }
func (*CreateBox) Description() string {
	return "Ouvre une box et le compte de son gérant, qui reçoit son mot de passe par e-mail"
}
func (b *CreateBox) Flags(flags *flag.FlagSet) {
	flags.StringVar(&b.slug, "slug", "", "Son adresse : lyon pour lyon.<TENANCY_DOMAIN> (tiré du nom par défaut)")
	flags.StringVar(&b.email, "email", "", "L'e-mail du gérant")
	flags.StringVar(&b.firstName, "prenom", "", "Le prénom du gérant")
	flags.StringVar(&b.lastName, "nom", "", "Le nom du gérant")
}
func (*CreateBox) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NOM", Description: "Le nom de la box", Many: true}}
}

func (b *CreateBox) Run(ctx context.Context, c *console.Console) error {
	name := strings.TrimSpace(strings.Join(c.Args, " "))
	if name == "" || b.email == "" || b.firstName == "" || b.lastName == "" {
		return errors.New("il faut le nom de la box, et --email, --prenom et --nom du gérant")
	}
	box, owner, err := actions.OpenBox(ctx,
		models.BoxSettings{Name: name, Slug: b.slug},
		models.User{FirstName: b.firstName, LastName: b.lastName, Email: b.email})
	if err != nil {
		return err
	}
	c.Success(fmt.Sprintf("Box %q ouverte à l'adresse %s ; %s a reçu son mot de passe.", box.Name, box.Slug, owner.Email))
	return nil
}
