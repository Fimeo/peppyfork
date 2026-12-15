package feature_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/log"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/features"
	appmails "app/mails"
	"app/models"
	"app/tenancy"
	"app/tests"
)

// twoBoxes starts the application with the box of the migrations (ma-box) and a second one, lyon,
// both with every feature, their subdomains under chalk.test.
func twoBoxes(t *testing.T) (first *laraveltest.Client, lyon *laraveltest.Client, lyonBox models.BoxSettings) {
	t.Helper()
	first = tests.New(t, laraveltest.Env(map[string]string{"TENANCY_DOMAIN": "chalk.test"}))
	tests.EveryFeature(t, first)
	lyonBox = models.BoxSettings{Name: "CrossFit Lyon", Slug: "lyon"}
	if err := model.Create(tests.WithoutBox(first), &lyonBox); err != nil {
		t.Fatal(err)
	}
	lyon = tests.InBox(first, lyonBox.ID)
	if err := features.EnableAll(lyon.Context(), &lyonBox); err != nil {
		t.Fatal(err)
	}
	return first, lyon, lyonBox
}

func TestABoxSeesAndChangesOnlyItsOwnRows(t *testing.T) {
	first, lyon, _ := twoBoxes(t)
	mine := first.Create(factories.User)
	theirs := lyon.Create(factories.User)

	if _, err := model.Find[models.User](first.Context(), theirs.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the first box found lyon's member: %v", err)
	}
	if _, err := model.Find[models.User](lyon.Context(), theirs.ID); err != nil {
		t.Fatal(err)
	}
	changed, err := model.Query[models.User]().WhereEq("id", theirs.ID).Update(first.Context(), db.Values{"first_name": "Piraté"})
	if err != nil || changed != 0 {
		t.Fatalf("the first box changed %d of lyon's rows (%v)", changed, err)
	}
	gone, err := db.Exec(first.Context(), "delete from users where id = ?", theirs.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := gone.RowsAffected(); n != 0 {
		t.Fatalf("the first box deleted %d of lyon's rows", n)
	}
	ids, err := model.Query[models.User]().Pluck[int64](lyon.Context(), "id")
	if err != nil || len(ids) != 1 || ids[0] != theirs.ID {
		t.Fatalf("lyon sees users %v (%v), want only %d and not %d", ids, err, theirs.ID, mine.ID)
	}
}

func TestARowCannotBeWrittenIntoAnotherBox(t *testing.T) {
	first, _, lyonBox := twoBoxes(t)
	_, err := db.Exec(first.Context(), `insert into exercises (box_id, name, category, created_at, updated_at)
		values (?, 'Intrus', 'other', now(), now())`, lyonBox.ID)
	if err == nil {
		t.Fatal("the first box wrote a row into lyon")
	}
	var noBox = log.Without(first.Context(), "box")
	if err := model.Create(noBox, &models.Exercise{Name: "Sans box", Category: "other"}); err == nil {
		t.Fatal("a row was written without a box")
	}
}

func TestTheSameEmailMayJoinTwoBoxes(t *testing.T) {
	first, lyon, _ := twoBoxes(t)
	member := first.Create(factories.User)
	lyon.Create(factories.User, func(u *models.User) { u.Email = member.Email })
}

func TestTheSubdomainOrTheHeaderChoosesTheBox(t *testing.T) {
	_, lyon, _ := twoBoxes(t)
	member := lyon.Create(factories.User)
	login := map[string]string{"email": member.Email, "password": "password", "device": "test"}
	guest := lyon.NewBrowser() // acts for no box: only the host or the header names one

	guest.PostJSON("http://lyon.chalk.test/api/v1/tokens", login).AssertCreated()
	guest.WithHeader(tenancy.Header, "lyon").PostJSON("/api/v1/tokens", login).AssertCreated()
	guest.PostJSON("http://ma-box.chalk.test/api/v1/tokens", login).AssertUnprocessable()
	guest.WithHeader(tenancy.Header, "ma-box").PostJSON("/api/v1/tokens", login).AssertUnprocessable()
}

func TestATokenOpensOnlyItsOwnBox(t *testing.T) {
	_, lyon, _ := twoBoxes(t)
	member := lyon.Create(factories.User)
	guest := lyon.NewBrowser().WithHeader(tenancy.Header, "lyon")
	token := guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password", "device": "test"}).
		AssertCreated().JSON[issued]().Token

	guest.WithToken(token).Get("/api/v1/me").AssertOK()
	guest.WithToken(token).WithHeader(tenancy.Header, "ma-box").Get("/api/v1/me").AssertUnauthorized()
}

func TestAnUnknownBoxIsNotFound(t *testing.T) {
	first, _, _ := twoBoxes(t)
	guest := first.NewBrowser()

	guest.Get("http://nope.chalk.test/connexion").AssertNotFound()
	guest.WithHeader(tenancy.Header, "nope").Get("/api/v1/openapi.json").AssertNotFound()
	guest.Get("http://lyon.chalk.test/connexion").AssertOK()
}

func TestScheduledTasksVisitEveryBox(t *testing.T) {
	first, _, lyonBox := twoBoxes(t)
	box, _ := models.Box(first.Context())
	var visited []int64
	err := tenancy.Each(log.Without(first.Context(), "box"), func(ctx context.Context) error {
		id, _ := tenancy.ID(ctx)
		visited = append(visited, id)
		return nil
	})
	if err != nil || len(visited) != 2 || visited[0] != box.ID || visited[1] != lyonBox.ID {
		t.Fatalf("visited %v (%v), want %d then %d", visited, err, box.ID, lyonBox.ID)
	}
}

// TestEveryBoxTableIsGuarded keeps a new table from leaking: a table holds a box's rows (box_id)
// under row level security, or is one of the shared ones. Row level security binds the app only
// because it does not connect as a superuser.
func TestEveryBoxTableIsGuarded(t *testing.T) {
	client := tests.New(t)
	shared := map[string]bool{
		"cache": true, "cache_locks": true, "failed_jobs": true, "features": true,
		"job_batch_jobs": true, "job_batches": true, "jobs": true, "migrations": true, "sessions": true,
		"laraveltest_build": true, // the test database copy's own bookkeeping
	}
	type table struct {
		Name     string `db:"name"`
		HasBox   bool   `db:"has_box"`
		Guarded  bool   `db:"guarded"`
		Policies int    `db:"policies"`
	}
	tables, err := db.Select[table](client.Context(), `select c.relname as name,
		exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = c.relname and column_name = 'box_id') as has_box,
		c.relrowsecurity and c.relforcerowsecurity as guarded,
		(select count(*) from pg_policy p where p.polrelid = c.oid) as policies
		from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r'`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tb := range tables {
		if shared[tb.Name] {
			continue
		}
		if tb.Name == "box_settings" { // the boxes themselves: each sees its own row
			tb.HasBox = true
		}
		if !tb.HasBox || !tb.Guarded || tb.Policies == 0 {
			t.Errorf("%s: box_id %v, row level security %v, %d policies: give it a box_id and the box_isolation policy, or list it as shared", tb.Name, tb.HasBox, tb.Guarded, tb.Policies)
		}
	}
	bypasses, err := db.Select[bool](client.Context(), "select rolsuper or rolbypassrls from pg_roles where rolname = current_user")
	if err != nil || len(bypasses) != 1 || bypasses[0] {
		t.Fatalf("the database user bypasses row level security (%v): connect as a user that is neither superuser nor bypassrls", err)
	}
}

func TestABoxChangesOnlyItsOwnSettings(t *testing.T) {
	first, lyon, lyonBox := twoBoxes(t)
	manager := lyon.Create(factories.Manager)
	lyon = lyon.ActingAs(&manager)
	box, _ := models.Box(first.Context())

	lyon.Get("/parametres").AssertOK().AssertProp("box.name", "CrossFit Lyon")
	lyon.Get("/parametres/facturation").AssertOK().AssertProp("box.name", "CrossFit Lyon")
	if n, _ := model.Query[models.BoxSettings]().Count(lyon.Context()); n != 1 {
		t.Fatalf("lyon sees %d boxes, want only itself", n)
	}
	changed, err := model.Query[models.BoxSettings]().WhereEq("id", box.ID).Update(lyon.Context(), db.Values{"name": "Piraté"})
	if err != nil || changed != 0 {
		t.Fatalf("lyon changed %d other boxes (%v)", changed, err)
	}
	first.AssertDatabaseMissing("box_settings", db.Values{"name": "Piraté"})
	tests.InBox(first, lyonBox.ID).AssertDatabaseHas("box_settings", db.Values{"id": lyonBox.ID, "name": "CrossFit Lyon"})
}

func TestOpeningABoxGivesItsOwnerAnAccountAndItsEssentials(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TENANCY_DOMAIN": "chalk.test"}))
	mails := mailtest.New(client)
	client.Command("box:create --slug nantes --email Gerant@Nantes.fr --prenom Léa --nom Martin CrossFit Nantes").AssertSuccessful()
	client.Command("box:create --slug nantes --email autre@nantes.fr --prenom A --nom B Autre").AssertFailed()

	box, err := model.Query[models.BoxSettings]().WhereEq("slug", "nantes").First(tests.WithoutBox(client))
	if err != nil {
		t.Fatal(err)
	}
	nantes := tests.InBox(client, box.ID)
	nantes.AssertDatabaseHas("users", db.Values{"email": "gerant@nantes.fr", "role": models.Owner})
	if n, _ := model.Query[models.EmailTemplate]().Count(nantes.Context()); n == 0 {
		t.Fatal("the new box has no email templates")
	}
	if n, _ := model.Query[models.ReminderRule]().Count(nantes.Context()); n == 0 {
		t.Fatal("the new box has no reminder rules")
	}
	client.AssertDatabaseMissing("users", db.Values{"email": "gerant@nantes.fr"})
	if sent := mails.Sent[appmails.Templated](); len(sent) != 1 {
		t.Fatalf("%d emails sent, want the welcome email", len(sent))
	}
}
