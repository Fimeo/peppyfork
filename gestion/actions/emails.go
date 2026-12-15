package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
	"app/services"
)

// DefaultTemplate is an email the box can rewrite in Communication → E-mails...
type DefaultTemplate struct {
	Key         string
	Label       string
	Subject     string
	Body        string
	Setting     string // the notification switch in the box settings that turns it on, if any
	Placeholder []string
}

var DefaultTemplates = []DefaultTemplate{
	{Key: "welcome", Label: "Bienvenue (création de compte)", Setting: "welcome",
		Subject:     "Bienvenue chez {{box}} !",
		Body:        "Bonjour {{prenom}},\n\nTon compte {{box}} est prêt. Ton identifiant est {{email}} et ton mot de passe provisoire : {{mot_de_passe}}\n\nÀ très vite à la box !",
		Placeholder: []string{"prenom", "nom", "email", "mot_de_passe", "box"}},
	{Key: "booking_confirmed", Label: "Réservation confirmée", Setting: "booking_confirmation",
		Subject:     "Réservation confirmée : {{cours}} {{date}}",
		Body:        "Bonjour {{prenom}},\n\nTa place est réservée pour {{cours}} le {{date}} à {{heure}}.\n\nPense à annuler au moins {{delai}} h avant si tu ne peux pas venir.",
		Placeholder: []string{"prenom", "cours", "date", "heure", "delai", "box"}},
	{Key: "booking_cancelled", Label: "Réservation annulée", Setting: "booking_cancelled",
		Subject:     "Réservation annulée : {{cours}} {{date}}",
		Body:        "Bonjour {{prenom}},\n\nTa réservation pour {{cours}} le {{date}} à {{heure}} a été annulée.",
		Placeholder: []string{"prenom", "cours", "date", "heure", "box"}},
	{Key: "waitlist_promoted", Label: "Place libérée (liste d'attente)", Setting: "waitlist_promoted",
		Subject:     "Une place s'est libérée : {{cours}} {{date}}",
		Body:        "Bonne nouvelle {{prenom}} !\n\nUne place s'est libérée : tu es inscrit(e) à {{cours}} le {{date}} à {{heure}}.\n\nSi tu ne peux plus venir, pense à annuler.",
		Placeholder: []string{"prenom", "cours", "date", "heure", "box"}},
	{Key: "class_cancelled", Label: "Cours annulé par la box", Setting: "class_cancelled",
		Subject:     "Cours annulé : {{cours}} {{date}}",
		Body:        "Bonjour {{prenom}},\n\nLe cours {{cours}} du {{date}} à {{heure}} est annulé. {{raison}}\n\nTa séance t'a été recréditée. Désolé pour ce changement !",
		Placeholder: []string{"prenom", "cours", "date", "heure", "raison", "box"}},
	{Key: "class_moved", Label: "Cours déplacé par la box", Setting: "class_moved",
		Subject:     "Cours déplacé : {{cours}} {{date}} à {{heure}}",
		Body:        "Bonjour {{prenom}},\n\nLe cours {{cours}} prévu le {{ancienne_date}} à {{ancienne_heure}} est déplacé au {{date}} à {{heure}}.\n\nTa place est conservée. Si ce nouvel horaire ne te convient pas, tu peux annuler depuis ton espace.",
		Placeholder: []string{"prenom", "cours", "ancienne_date", "ancienne_heure", "date", "heure", "box"}},
	{Key: "no_show", Label: "Absence à un cours réservé", Setting: "",
		Subject:     "Absence au cours {{cours}} du {{date}}",
		Body:        "Bonjour {{prenom}},\n\nTu étais inscrit(e) au cours {{cours}} le {{date}} à {{heure}}, mais on ne t'a pas vu(e) à la box. {{consequences}}\n\nSi tu ne peux pas venir, pense à annuler au moins {{delai}} h avant : ta place profite à quelqu'un d'autre. Une erreur ? Réponds à cet e-mail ou passe à l'accueil.",
		Placeholder: []string{"prenom", "cours", "date", "heure", "delai", "consequences", "box"}},
	{Key: "media_tagged", Label: "Identification sur une photo", Setting: "media_tagged",
		Subject:     "Tu as été identifié(e) sur une photo",
		Body:        "Bonjour {{prenom}},\n\nTu as été identifié(e) sur une photo du cours {{cours}} du {{date}}. Retrouve-la dans ton espace : {{lien}}\n\nTu préfères ne pas apparaître ? Retire ton nom depuis la photo, ou choisis « Ne pas m'identifier sur les photos » dans ton compte.",
		Placeholder: []string{"prenom", "cours", "date", "heure", "lien", "box"}},
	{Key: "subscription_expiring", Label: "Abonnement bientôt terminé", Setting: "subscription_expiry",
		Subject:     "Ton abonnement {{formule}} se termine bientôt",
		Body:        "Bonjour {{prenom}},\n\nTon abonnement {{formule}} se termine le {{fin}}. Passe nous voir à l'accueil ou réponds à cet e-mail pour le renouveler.",
		Placeholder: []string{"prenom", "formule", "fin", "box"}},
	{Key: "payment_failed", Label: "Paiement refusé", Setting: "payment_failed",
		Subject:     "Ton paiement n'est pas passé",
		Body:        "Bonjour {{prenom}},\n\nLe paiement de {{montant}} pour {{libelle}} a été refusé. Merci de mettre à jour ton moyen de paiement ou de passer à l'accueil.",
		Placeholder: []string{"prenom", "montant", "libelle", "box"}},
	{Key: "payment_link", Label: "Lien de paiement", Setting: "",
		Subject:     "Ton paiement pour {{formule}}",
		Body:        "Bonjour {{prenom}},\n\nVoici le lien pour régler ton abonnement {{formule}} ({{montant}}) : {{lien}}",
		Placeholder: []string{"prenom", "formule", "montant", "lien", "box"}},
	{Key: "new_feed_post", Label: "Nouvelle actu de la box", Setting: "new_feed_post",
		Subject:     "{{titre}}",
		Body:        "Bonjour {{prenom}},\n\n{{texte}}",
		Placeholder: []string{"prenom", "titre", "texte", "box"}},
	{Key: "reminder_inactive", Label: "Relance : absence prolongée", Setting: "",
		Subject:     "On ne t'a pas vu depuis un moment, {{prenom}} !",
		Body:        "Bonjour {{prenom}},\n\nÇa fait {{jours}} jours qu'on ne t'a pas vu à la box. Tout va bien ? Les coachs t'attendent : réserve ta prochaine séance dès maintenant !",
		Placeholder: []string{"prenom", "jours", "box"}},
	{Key: "reminder_frequency", Label: "Relance : fréquence en baisse", Setting: "",
		Subject:     "Besoin d'un coup de boost, {{prenom}} ?",
		Body:        "Bonjour {{prenom}},\n\nTu viens moins souvent ces dernières semaines ({{recent}} séances sur les 4 dernières semaines contre {{avant}} en moyenne). Si quelque chose ne va pas, dis-le-nous : on adapte volontiers ton programme.",
		Placeholder: []string{"prenom", "recent", "avant", "box"}},
	{Key: "trial_followup", Label: "Suivi après séance d'essai", Setting: "",
		Subject:     "Alors, cette première séance ?",
		Body:        "Bonjour {{prenom}},\n\nMerci d'être venu(e) essayer {{box}} ! On espère que ça t'a plu. Réponds à cet e-mail pour connaître nos formules et démarrer.",
		Placeholder: []string{"prenom", "box"}},
	{Key: "trial_request", Label: "Demande d'essai reçue (prospect)", Setting: "",
		Subject:     "Bienvenue chez {{box}}, {{prenom}} !",
		Body:        "Bonjour {{prenom}},\n\nMerci pour ta demande, on a hâte de te rencontrer ! {{essai}}\n\nUne question ? Réponds simplement à cet e-mail.",
		Placeholder: []string{"prenom", "essai", "box"}},
	{Key: "new_prospect", Label: "Nouveau prospect (équipe)", Setting: "",
		Subject:     "Nouveau prospect : {{nom}}",
		Body:        "{{nom}} vient de remplir le formulaire d'essai ({{email}}, {{telephone}}).\n\nSéance d'essai : {{essai}}.\n\nÀ suivre dans les prospects : {{lien}}",
		Placeholder: []string{"nom", "email", "telephone", "essai", "lien", "box"}},
	{Key: "birthday", Label: "Anniversaire", Setting: "",
		Subject:     "Joyeux anniversaire {{prenom}} !",
		Body:        "Toute l'équipe de {{box}} te souhaite un joyeux anniversaire ! 🎉",
		Placeholder: []string{"prenom", "box"}},
	{Key: "password_reset", Label: "Nouveau mot de passe", Setting: "",
		Subject:     "Ton nouveau mot de passe {{box}}",
		Body:        "Bonjour {{prenom}},\n\nVoici ton nouveau mot de passe provisoire : {{mot_de_passe}}\n\nChange-le à ta prochaine connexion.",
		Placeholder: []string{"prenom", "mot_de_passe", "box"}},
	{Key: "login_code", Label: "Code de connexion", Setting: "",
		Subject:     "Ton code de connexion {{box}}",
		Body:        "Bonjour {{prenom}},\n\nVoici ton code pour te connecter : {{code}}\n\nIl est valable {{minutes}} minutes. Si tu n'as rien demandé, ignore cet e-mail : ton compte ne risque rien.",
		Placeholder: []string{"prenom", "code", "minutes", "box"}},
	{Key: "message", Label: "Message libre (e-mails envoyés à la main)", Setting: "",
		Subject:     "{{sujet}}",
		Body:        "Bonjour {{prenom}},\n\n{{message}}",
		Placeholder: []string{"prenom", "sujet", "message", "box"}},
	{Key: "invoice", Label: "Facture ou avoir (PDF joint)", Setting: "",
		Subject:     "Ta {{document}} {{numero}}",
		Body:        "Bonjour {{prenom}},\n\nTu trouveras ci-joint ta {{document}} {{numero}} d'un montant de {{montant}}.\n\nMerci et à bientôt à la box !",
		Placeholder: []string{"prenom", "document", "numero", "montant", "box"}},
	{Key: "payment_reminder_1", Label: "Relance impayé : premier rappel", Setting: "",
		Subject:     "Rappel : ton paiement de {{montant}} est en attente",
		Body:        "Bonjour {{prenom}},\n\nLe paiement de {{montant}} pour {{libelle}} a été refusé le {{date}} et n'est pas encore réglé. Passe à l'accueil ou mets à jour ton moyen de paiement pour le régulariser.\n\n{{suspension}}",
		Placeholder: []string{"prenom", "montant", "libelle", "date", "jours", "suspension", "box"}},
	{Key: "payment_reminder_2", Label: "Relance impayé : deuxième rappel", Setting: "",
		Subject:     "Deuxième rappel : paiement de {{montant}} à régulariser",
		Body:        "Bonjour {{prenom}},\n\nSauf erreur de notre part, le paiement de {{montant}} pour {{libelle}}, refusé le {{date}}, est toujours en attente. Merci de le régler rapidement à l'accueil ou en mettant à jour ton moyen de paiement.\n\n{{suspension}}",
		Placeholder: []string{"prenom", "montant", "libelle", "date", "jours", "suspension", "box"}},
	{Key: "payment_reminder_3", Label: "Relance impayé : dernier rappel", Setting: "",
		Subject:     "Dernier rappel : paiement de {{montant}} à régulariser",
		Body:        "Bonjour {{prenom}},\n\nLe paiement de {{montant}} pour {{libelle}} est impayé depuis le {{date}} ({{jours}} jours). Sans règlement de ta part, nous devrons suspendre ton accès aux réservations.\n\n{{suspension}}",
		Placeholder: []string{"prenom", "montant", "libelle", "date", "jours", "suspension", "box"}},
	{Key: "low_stock", Label: "Alerte stock bas (équipe)", Setting: "low_stock_alert",
		Subject:     "Stock bas : {{produit}}",
		Body:        "Il ne reste que {{stock}} {{produit}} en stock. Pense à recommander.",
		Placeholder: []string{"produit", "stock", "box"}},
}

func DefaultTemplateFor(key string) (DefaultTemplate, bool) {
	for _, t := range DefaultTemplates {
		if t.Key == key {
			return t, true
		}
	}
	return DefaultTemplate{}, false
}

// EnsureTemplates creates the box's editable copy of every default email that is missing...
func EnsureTemplates(ctx context.Context) error {
	existing, err := model.Query[models.EmailTemplate]().Pluck[string](ctx, "key")
	if err != nil {
		return err
	}
	for _, t := range DefaultTemplates {
		if slices.Contains(existing, t.Key) {
			continue
		}
		if _, _, err := model.FirstOrCreate[models.EmailTemplate](ctx,
			db.Values{"key": t.Key},
			db.Values{"subject": t.Subject, "body": t.Body, "enabled": true},
		); err != nil {
			return err
		}
	}
	return nil
}

// Notify fills the box's template for key and queues it for user, unless the box turned it off...
func Notify(ctx context.Context, key string, user models.User, vars map[string]string) error {
	if user.Email == "" {
		return nil
	}
	return NotifyAddress(ctx, key, &user.ID, user.Email, user.FirstName, vars)
}

func NotifyAddress(ctx context.Context, key string, userID *int64, email, firstName string, vars map[string]string) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	if !notificationOn(box, key) {
		return nil
	}
	tpl, err := templateFor(ctx, key)
	if err != nil || !tpl.Enabled {
		return err
	}
	return queueEmail(ctx, box, tpl, userID, email, firstName, vars)
}

// SendTest emails the template to the person trying it: the box's notification switches don't
// apply to a test, only the template's own switch does, and then the team hears why nothing left...
func SendTest(ctx context.Context, key string, user models.User, vars map[string]string) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	tpl, err := templateFor(ctx, key)
	if err != nil {
		return err
	}
	if !tpl.Enabled {
		return templateOff(key)
	}
	return queueEmail(ctx, box, tpl, &user.ID, user.Email, user.FirstName, vars)
}

// RequireTemplate refuses an email the team sends by hand when its template is turned off, rather
// than reporting a send that never happens; automatic emails skip such a template silently instead...
func RequireTemplate(ctx context.Context, key string) error {
	tpl, err := templateFor(ctx, key)
	if err != nil {
		return err
	}
	if !tpl.Enabled {
		return templateOff(key)
	}
	return nil
}

func templateOff(key string) error {
	label := key
	if d, ok := DefaultTemplateFor(key); ok {
		label = d.Label
	}
	return refuse("Le modèle « %s » est désactivé : active-le dans E-mails & relances pour l'envoyer.", label)
}

// templateFor returns the box's copy of the template, or the default one the box never saved.
func templateFor(ctx context.Context, key string) (models.EmailTemplate, error) {
	tpl, err := model.Query[models.EmailTemplate]().WhereEq("key", key).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		d, ok := DefaultTemplateFor(key)
		if !ok {
			return tpl, fmt.Errorf("unknown email template: %s", key)
		}
		return models.EmailTemplate{Key: key, Subject: d.Subject, Body: d.Body, Enabled: true}, nil
	}
	return tpl, err
}

func queueEmail(ctx context.Context, box models.BoxSettings, tpl models.EmailTemplate, userID *int64, email, firstName string, vars map[string]string) error {
	return queueEmailWith(ctx, box, tpl, userID, email, firstName, vars, 0)
}

// queueEmailWith queues the email with the PDF of an invoice attached, when invoiceID is set...
func queueEmailWith(ctx context.Context, box models.BoxSettings, tpl models.EmailTemplate, userID *int64, email, firstName string, vars map[string]string, invoiceID int64) error {
	values := map[string]string{"prenom": firstName, "box": box.Name}
	secrets := map[string]string{}
	for k, v := range vars {
		if secretVars[k] {
			secrets[k] = v
			continue
		}
		values[k] = v
	}
	sent := models.SentEmail{
		UserID:      userID,
		ToEmail:     email,
		TemplateKey: tpl.Key,
		Subject:     withoutUnknown(Fill(tpl.Subject, values), nil),
		Body:        withoutUnknown(Fill(tpl.Body, values), secretVars),
		Status:      "queued",
	}
	if err := model.Create(ctx, &sent); err != nil {
		return err
	}

	job := SendEmailJob{SentEmailID: sent.ID, InvoiceID: invoiceID}
	if len(secrets) > 0 {
		var err error
		if job.Secrets, err = crypt.Encrypt(ctx, secrets); err != nil {
			return err
		}
	}
	_, err := queue.Dispatch(ctx, job)
	return err
}

// secretVars are filled in only when the email leaves: the copy kept in the history and shown to
// the team keeps their placeholder, and the queued job carries them encrypted...
var secretVars = map[string]bool{"mot_de_passe": true, "code": true}

func Fill(text string, values map[string]string) string {
	pairs := make([]string, 0, len(values)*2)
	for k, v := range values {
		pairs = append(pairs, "{{"+k+"}}", v)
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

var placeholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

// withoutUnknown blanks the variables nobody filled in, such as one a rule's email does not provide,
// so a member never reads a raw {{variable}}; the body keeps the secret ones until the email leaves...
func withoutUnknown(text string, keep map[string]bool) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		if keep[placeholder.FindStringSubmatch(match)[1]] {
			return match
		}
		return ""
	})
}

func notificationOn(box models.BoxSettings, key string) bool {
	d, ok := DefaultTemplateFor(key)
	if !ok || d.Setting == "" {
		return true
	}
	n := box.Notifications.V
	switch d.Setting {
	case "welcome":
		return n.Welcome
	case "booking_confirmation":
		return n.BookingConfirmation
	case "booking_cancelled":
		return n.BookingCancelled
	case "waitlist_promoted":
		return n.WaitlistPromoted
	case "class_cancelled":
		return n.ClassCancelled
	case "class_moved":
		return n.ClassMoved
	case "subscription_expiry":
		return n.SubscriptionExpiry
	case "payment_failed":
		return n.PaymentFailed
	case "new_feed_post":
		return n.NewFeedPost
	case "low_stock_alert":
		return n.LowStockAlert
	case "media_tagged":
		return n.MediaTagged
	}
	return true
}

// SendEmailJob delivers one email from the outbox and records how it went...
type SendEmailJob struct {
	SentEmailID int64
	Secrets     string
	InvoiceID   int64
}

func (SendEmailJob) JobOptions() queue.Options {
	return queue.Options{Queue: "emails", Tries: 4}
}

func (j SendEmailJob) Handle(ctx context.Context) error {
	sent, err := model.Find[models.SentEmail](ctx, j.SentEmailID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	if sent.Status == "sent" {
		return nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}

	body := sent.Body
	if j.Secrets != "" {
		secrets, err := crypt.Decrypt[map[string]string](ctx, j.Secrets)
		if err != nil {
			return err
		}
		body = Fill(body, secrets)
	}
	message := mails.Templated{
		Subject:    sent.Subject,
		Paragraphs: strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n\n"),
		BoxName:    box.Name,
		Footer:     strings.TrimSpace(box.Name + " · " + box.Address + " " + box.Zip + " " + box.City),
	}
	if j.InvoiceID != 0 {
		inv, err := model.Query[models.Invoice]().With("credited_invoice").Find(ctx, j.InvoiceID)
		if err != nil {
			return err
		}
		message.Attachments = []mail.Attachment{mail.AttachData(InvoicePDF(inv, box.Location()), inv.FileName())}
	}
	if err := mail.To(mail.Addr(sent.ToEmail)).Send(ctx, message); err != nil {
		slog.WarnContext(ctx, "Email could not be sent.", "sent_email_id", sent.ID, "template", sent.TemplateKey, "error", err)
		if updateErr := model.Update(ctx, &sent, db.Values{"status": "failed", "error": err.Error()}); updateErr != nil {
			return errors.Join(err, updateErr)
		}
		return err
	}

	return model.Update(ctx, &sent, db.Values{"status": "sent", "error": "", "sent_at": date.Now(ctx)})
}

func (j SendEmailJob) Failed(ctx context.Context, err error) error {
	_, updateErr := db.Table("sent_emails").WhereEq("id", j.SentEmailID).
		Update(ctx, db.Values{"status": "failed", "error": err.Error()})
	return updateErr
}

// BoxURL is the absolute address of a path on the box's own site: lyon.chalk.fr for the box lyon
// once TENANCY_DOMAIN is chalk.fr, with APP_URL's scheme and port; APP_URL itself otherwise. Emails
// sent by a job need it, since only a request knows the host it came to.
func BoxURL(ctx context.Context, path string) string {
	root := strings.TrimRight(config.From(ctx).App.URL, "/")
	domain := services.From(ctx).Tenancy.Domain
	box, err := models.Box(ctx)
	if domain == "" || err != nil {
		return root + path
	}
	app, err := url.Parse(root)
	if err != nil || app.Scheme == "" {
		return root + path
	}
	host := box.Slug + "." + domain
	if port := app.Port(); port != "" {
		host = net.JoinHostPort(host, port)
	}
	return app.Scheme + "://" + host + path
}
