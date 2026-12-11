# API adhérent (REST, v1)

L'API qui permet à une interface externe, comme Peppy+, de proposer l'espace adhérent :

- planning et fiche d'un cours ;
- réservations et pointage ;
- WOD, scores, performances ;
- formules, factures et actus de la box.

Elle couvre les mêmes règles que l'espace adhérent `/espace`, car elle appelle les mêmes actions.

La spécification OpenAPI 3.1 de l'API est servie, sans jeton, à `GET /api/v1/openapi.json` (source : `resources/openapi.json`). Elle détaille chaque route, ses paramètres, ses corps et ses réponses ; ce guide en explique les règles.

## Généralités

- **Adresse** : `/api/v1/...`.
- **Activation** : l'API répond 404 tant que la box n'a pas la fonctionnalité `member_api` (voir le README). Les routes d'une fonctionnalité éteinte répondent aussi 404 : `programming` pour les WOD, `performances` pour les scores, mouvements et performances, `checkin`, `invoices`, `feed`, et `login_codes` pour la connexion par code.
- **Format** : JSON en entrée (`Content-Type: application/json`) et en sortie.
- **Dates** : les instants sont en RFC 3339, en UTC (`2026-12-14T17:30:00Z`). Les jours sont au format `AAAA-MM-JJ`, dans le fuseau de la box.
- **Montants** : en centimes (`price_cents`).
- **Authentification** : chaque appel envoie un jeton dans l'en-tête `Authorization: Bearer <jeton>`. Le jeton s'obtient avec `POST /api/v1/tokens`, avec le mot de passe ou un code reçu par e-mail ou SMS.
  - Chaque appareil a son jeton, listé par `GET /api/v1/devices`.
  - Un jeton est révoqué à la déconnexion (`DELETE /api/v1/tokens/current` ou `DELETE /api/v1/devices/{id}`). Tous les jetons de l'adhérent sont révoqués quand il change ou réinitialise son mot de passe, et quand son compte est archivé.
  - Un jeton inutilisé pendant 90 jours expire : l'appel suivant répond `401`.
  - Seuls les comptes adhérents (rôle `member`, actifs) peuvent en obtenir un. Les comptes de l'équipe utilisent le back-office.
- **CORS** : `/api/*` accepte toutes les origines, et l'API n'utilise pas de cookie. Une interface hébergée ailleurs peut donc l'appeler directement.

### Erreurs

Toutes les erreurs ont la forme `{"message": "…"}`, avec en plus `errors` pour une validation.

| Statut | Quand | Corps |
| --- | --- | --- |
| `400` | Le corps n'est pas du JSON valide. | `{"message": "The request body is not valid JSON."}` |
| `401` | Jeton absent, inconnu, révoqué ou expiré, ou compte qui n'est plus un adhérent actif. Il faut se reconnecter. | `{"message": "Unauthenticated."}` |
| `404` | La ressource n'existe pas, ou n'est pas visible par l'adhérent (cours pas encore publié, réservation de quelqu'un d'autre…), ou la fonctionnalité de la route est éteinte. | `{"message": "Not Found"}` |
| `422` | Une règle de la box refuse l'action, avec un message à afficher tel quel (« Cours complet », « Tu as déjà 2 réservations à venir »…). | `{"message": "Ce cours a déjà commencé"}` |
| `422` | Une validation échoue. `message` reprend la première erreur, suivie de « (and N more error) » s'il y en a d'autres. | `{"message": "…", "errors": {"champ": ["…"]}}` |
| `429` | Trop de tentatives (connexion, demande de code). | `{"message": "…"}` |

L'API n'utilise pas le statut `403` : ce que l'adhérent ne peut pas voir répond `404`.

## Session

### `POST /api/v1/tokens`

L'adhérent se connecte au choix avec son mot de passe ou avec un code reçu par e-mail ou par SMS :

- `{"email": "…", "password": "…", "device": "Peppy+ sur iPhone"}` ;
- `{"email": "…", "code": "482913", "device": "…"}`, avec un code demandé juste avant via `POST /api/v1/login-codes`.

Le champ `device` est facultatif ; il sert à reconnaître le jeton.

Réponse `201` : `{"token": "bx_…", "user": User}`.

Erreurs :
- `422` si le mot de passe est faux (`errors.email`), si le code est faux ou expiré (`errors.code`), ou si le compte n'est pas un compte adhérent ;
- `429` (`{"message": "Trop de tentatives. Réessaie dans une minute."}`) au-delà de 5 tentatives en une minute pour un même e-mail depuis une même adresse IP, ou de 20 en une heure pour un même compte.

### `POST /api/v1/login-codes`

Envoie un code de connexion à 6 chiffres. Entrée : `{"email": "…", "channel": "email" | "sms"}`.

- Par e-mail, le code part à l'adresse du compte. Le texte est le modèle « Code de connexion », modifiable dans E-mails & relances ; le code lui-même n'est jamais gardé dans l'historique des e-mails.
- Par SMS, il part au portable enregistré sur la fiche (un numéro français en 06/07 est accepté). Il faut configurer l'envoi de SMS (Telnyx) sur le serveur, voir le README.
- Le code reste valable 10 minutes, et ne sert qu'une fois. Un nouveau code remplace le précédent, et 5 essais faux l'annulent.

Réponse `202` : `{"message": "…"}`, toujours, avec un message générique selon le canal (« Si un compte adhérent correspond à cet e-mail, un code vient de t'être envoyé par e-mail. »). Elle est la même que l'e-mail ait un compte ou non, et même quand l'envoi est refusé (fiche sans portable valide pour un SMS, modèle d'e-mail désactivé) : l'API ne révèle pas qui est adhérent. Le refus est seulement journalisé côté serveur.

Erreurs :
- `422` pour une validation (e-mail invalide, `channel` inconnu) ;
- `429` (`{"message": "Too Many Attempts."}`, avec l'en-tête `Retry-After`) au-delà d'une demande par minute ou de 3 en 10 minutes pour un même e-mail, ou de 20 par heure depuis une même adresse IP.

### `DELETE /api/v1/tokens/current`

Révoque le jeton envoyé. Réponse `204`.

### `GET /api/v1/devices`

Les appareils connectés au compte, c'est-à-dire ses jetons, du plus récent au plus ancien : `{"data": [Device]}`.

```json
{ "id": 14, "name": "Peppy+ sur iPhone", "last_used_at": "…" | null, "created_at": "…", "current": true }
```

- `name` : le `device` donné à la connexion, vide sinon.
- `last_used_at` : dernière utilisation, à l'heure près.
- `current` : c'est le jeton de cet appel.

### `DELETE /api/v1/devices/{id}`

Déconnecte un appareil de l'adhérent, un téléphone perdu par exemple, en révoquant son jeton. Réponse `204`, ou `404` si l'appareil n'est pas à l'adhérent.

## Profil et box

### `GET /api/v1/me`

```json
{
  "user": User,
  "membership": Membership
}
```

`User` est le compte de l'adhérent, sans ce que l'équipe y note. C'est aussi le `user` renvoyé par `POST /api/v1/tokens` :

```json
{
  "id": 12, "first_name": "Léa", "last_name": "Martin", "email": "lea@…", "phone": "06…",
  "birthdate": "1990-04-02" | null,
  "address": "…", "zip": "69003", "city": "Lyon",
  "emergency_contact": "…",
  "medical_certificate_until": "2027-09-01" | null,
  "photo_tags_refused": false
}
```

`Membership` décrit ce que permet la formule de l'adhérent aujourd'hui :

```json
{
  "subscription": Subscription | null,
  "used": 2,
  "upcoming": 1,
  "show_workout": true,
  "show_attendees": true,
  "no_shows": 0,
  "no_show_window_days": 30,
  "no_show_ban_after": 3,
  "banned_until": null,
  "suspension": ""
}
```

- `subscription` : la formule qui couvre aujourd'hui, sous la même forme que dans `GET /api/v1/subscriptions` (avec son `offer`), ou `null` sans formule (drop-in, essai…).
- `used` : séances comptées dans la semaine ou le mois du quota, réservations à venir de cette période comprises.
- `upcoming` : réservations à venir.
- `no_shows` : absences comptées sur les `no_show_window_days` derniers jours ; au-delà de `no_show_ban_after` (0 : jamais), les réservations sont suspendues jusqu'à `banned_until`.
- `suspension` : message à afficher quand une réservation est bloquée pour un impayé, vide sinon.

### `GET /api/v1/box`

La fiche de la box, ses règles et son thème. Cette route est publique : une interface peut l'appeler sans jeton pour afficher le nom, le logo et les couleurs de la box dès l'écran de connexion. Sans jeton, `coaches` est vide.

```json
{
  "name": "CrossFit Lyon",
  "description": "…",
  "logo_url": "https://…/storage/logo.png",
  "address": "…", "zip": "69003", "city": "Lyon",
  "phone": "…", "email": "…", "website": "…", "instagram": "…",
  "latitude": 45.76, "longitude": 4.85,
  "timezone": "Europe/Paris",
  "theme": { "primary": "#1e40af", "primary_ink": "#ffffff", "primary_text": "#1e40af", "secondary": "#b2520f" },
  "rules": {
    "booking_window_days": 7,
    "booking_closes_minutes": 0,
    "cancellation_hours": 2,
    "waitlist_enabled": true,
    "late_cancel_uses_session": true,
    "no_show_uses_session": true,
    "no_show_fee_cents": 0,
    "wod_reveal": "day_before",
    "planning_visible_until": "2026-12-21T23:00:00Z",
    "next_planning_publication": null
  },
  "checkin": { "enabled": true, "qr": true, "geo": true, "required": false, "opens_minutes": 30, "closes_minutes": 15 },
  "coaches": [ Person ]
}
```

Le thème :
- `primary` est la couleur de la box ;
- `primary_ink` est le texte posé dessus (blanc ou noir) ;
- `primary_text` est une version assez foncée de `primary` pour du texte ou un lien sur fond blanc ;
- `secondary` est la seconde couleur, déjà rendue lisible sur blanc.

`Person` désigne quelqu'un d'autre que l'adhérent : `{"id": 3, "first_name": "Tom", "last_name": "Durand", "color": "#…"}`, sans coordonnées.

## Planning

### `GET /api/v1/classes?from=AAAA-MM-JJ&to=AAAA-MM-JJ`

Les cours entre `from` et `to` inclus. Par défaut, c'est la semaine en cours ; la période fait au plus 42 jours. Seuls les cours publiés sont listés, plus ceux que l'adhérent a déjà réservés.

```json
{
  "data": [ Class ],
  "visible_until": "2026-12-21T23:00:00Z"
}
```

`Class` :

```json
{
  "id": 81,
  "title": "CrossFit",
  "type": { "id": 2, "name": "CrossFit", "color": "#e11d48" },
  "starts_at": "…", "ends_at": "…",
  "capacity": 14,
  "booked": 9,
  "waitlisted": 0,
  "coach": Person | null,
  "cancelled": false,
  "cancel_reason": "",
  "booking": Booking | null
}
```

- `title` est le titre propre du cours, sinon le nom de son type.
- `booking` est la réservation active de l'adhérent sur ce cours (réservé ou en attente), sinon `null`.

### `GET /api/v1/classes/{id}`

Le cours, avec en plus :

```json
{
  "...": "les champs de Class",
  "attendees": ["Léa M.", "Tom D."] | null,
  "workout": Workout | null,
  "workout_focus": "Jambes / tirage",
  "late_cancellation": false,
  "cancellation_deadline": "…",
  "booking_opens_at": "…",
  "booking_closes_at": "…",
  "checkin": { "opens_at": "…", "closes_at": "…", "open": false }
}
```

- `attendees` vaut `null` quand la formule ne montre pas qui vient.
- `workout` vaut `null` tant que la séance n'est pas révélée, ou si la formule ne la montre pas. La box choisit quand la révéler, type de cours par type de cours : dès sa publication, la veille à 18 h, le jour même, ou après le dernier cours qui la suit.
- `workout_focus` est le thème de la séance, que la box peut annoncer avant son détail (vide sinon).
- `late_cancellation` est vrai si annuler maintenant ferait perdre la séance.

## Réservations

`Booking` :

```json
{ "id": 501, "class_id": 81, "status": "booked", "waitlist_position": null, "attendance": null, "checked_in_at": null, "late": false, "created_at": "…", "cancelled_at": null }
```

- `status` : `booked`, `waitlist`, `cancelled` ou `late_cancel` (annulée hors délai).
- `attendance` : `present`, `absent` ou `null` tant que l'appel n'est pas fait.
- `late` : vrai pour une annulation hors délai, comme le statut `late_cancel`.
- `created_at` : moment de la réservation. `cancelled_at` : moment de l'annulation, sinon `null`.

### `POST /api/v1/classes/{id}/bookings`

Réserve le cours, ou met l'adhérent en liste d'attente si le cours est complet.

Réponse `201` : `{"booking": Booking, "message": "C'est réservé, à bientôt à la box !"}`.

Erreur : `422` avec le motif (fenêtre de réservation, quota, cours complet sans liste d'attente, suspension…).

### `DELETE /api/v1/bookings/{id}`

Annule la réservation. Réponse `200` : `{"booking": Booking, "late": true, "message": "…"}`, où `late` dit si la séance est décomptée.

Erreur : `422` si le cours a commencé.

### `GET /api/v1/bookings?from=AAAA-MM-JJ&to=AAAA-MM-JJ&status=active|all`

Les réservations de l'adhérent sur des cours entre `from` et `to`. Par défaut, de 90 jours avant à 60 jours après aujourd'hui. La période fait au plus 6 ans.

`status=active` (par défaut) ne garde que les réservations actives (`booked` et `waitlist`). `status=all` ajoute les annulations.

```json
{ "data": [ { "...": "Booking", "class": Class } ] }
```

Les `class` incluses n'ont pas de `booking`.

### `POST /api/v1/checkins`

Valide la présence (si la box a activé le pointage). Entrée selon la méthode :

- QR code : `{"class_id": 81, "method": "qr", "expires": "…", "signature": "…"}`. Les valeurs `expires` et `signature` sont les paramètres du lien du QR code de l'entrée.
- Position : `{"class_id": 81, "method": "geo", "latitude": 45.76, "longitude": 4.85, "accuracy": 20}`.

Ajouter `"book": true` réserve le cours au passage si ce n'était pas fait.

Réponse `200` : `{"booking": Booking, "message": "Présence validée, bonne séance !"}`.

Erreur : `422` si l'adhérent est hors de la box, si le QR code a expiré, si le pointage est fermé…

## Programmation et scores

`Workout` :

```json
{
  "id": 40,
  "date": "2026-12-14",
  "title": "Fran",
  "type": { "id": 2, "name": "CrossFit", "color": "#e11d48" } | null,
  "class_id": null,
  "blocks": [ { "title": "WOD", "kind": "wod", "format": "For Time", "time_cap_min": 10, "content": "21-15-9\nThrusters 43/30 kg\nPull-ups" } ],
  "score_type": "time" | null,
  "can_score": true,
  "my_score": Performance | null
}
```

- `score_type` : `load` (en grammes), `time` (en secondes), `reps`, `distance` (en mètres), `rounds_reps` (`value` tours et `reps` répétitions en plus) ou `calories`. Il vaut `null` quand la séance ne se note pas.
- `can_score` : l'adhérent peut noter son score, parce qu'il est venu au cours ce jour-là.

### `GET /api/v1/workouts?from=AAAA-MM-JJ&to=AAAA-MM-JJ`

Les séances révélées aux adhérents sur la période (par défaut la semaine en cours, au plus 42 jours) : `{"data": [Workout]}`.

### `GET /api/v1/workouts/{id}`

La séance, avec `leaderboard` en plus :

```json
[ { "rank": 1, "name": "Léa M.", "score_type": "time", "value": 245, "reps": 0, "rx": true, "mine": false } ]
```

`leaderboard` vaut `null` quand la formule ne montre pas qui vient. L'appel répond `404` si la séance n'est pas encore révélée.

### `POST /api/v1/workouts/{id}/scores`

Entrée : `{"value": 245, "reps": 0, "rx": true, "note": "…"}`. Réponse `201` : `{"performance": Performance, "message": "…"}`.

Erreur : `422` si un score est déjà noté ; il faut alors le modifier avec `PUT /api/v1/performances/{id}`.

## Performances

`Exercise` : `{"id": 5, "name": "Back Squat", "category": "weightlifting", "score_type": "load"}`.

`Performance` :

```json
{
  "id": 900, "exercise_id": 5, "workout_id": null,
  "date": "2026-12-01", "score_type": "load",
  "value": 100000, "reps": 1, "rx": true, "note": "",
  "is_record": true,
  "exercise": Exercise | null,
  "workout": { "id": 40, "title": "Fran", "date": "…" } | null
}
```

Pour une charge, `value` est en grammes et `reps` est le nombre de répétitions (1 pour un 1RM).

### `GET /api/v1/exercises`

Le catalogue des mouvements de la box (hors archivés) : `{"data": [Exercise]}`.

### `GET /api/v1/performances?exercise_id=5`

L'historique de l'adhérent, du plus ancien au plus récent : `{"data": [Performance]}`. `is_record` marque son meilleur résultat sur chaque mouvement. Sans `exercise_id`, l'appel renvoie tout l'historique : mouvements et scores de WOD.

### `POST /api/v1/performances`

Entrée : `{"exercise_id": 5, "date": "2026-12-01", "value": 100000, "reps": 1, "rx": true, "note": ""}`.

Réponse `201` : `{"performance": Performance, "record": true, "message": "Nouveau record personnel sur Back Squat !"}`.

### `PUT /api/v1/performances/{id}`

Entrée : `{"date", "value", "reps", "rx", "note"}`. Le mouvement ne change pas. Réponse `200` : `{"performance": Performance}`.

### `DELETE /api/v1/performances/{id}`

Supprime le résultat. Réponse `204`.

## Formules et factures

### `GET /api/v1/subscriptions`

Les formules de l'adhérent, en cours puis passées : `{"data": [Subscription]}`.

```json
{
  "id": 7, "status": "active",
  "start_date": "2026-09-01", "end_date": null, "commitment_until": "2027-08-31",
  "sessions_left": null,
  "price_cents": 7900, "payment_method": "sepa",
  "paused_from": null, "paused_until": null,
  "offer": { "id": 2, "name": "Illimité", "kind": "membership", "description": "…", "price_cents": 7900, "max_sessions": null, "quota_period": "week", "max_future_bookings": 3, "sessions_count": null, "validity_days": null, "commitment_months": 12, "show_workout": true, "show_attendees": true }
}
```

- `status` : `pending`, `active`, `paused`, `past_due` (paiement refusé), `cancelled` ou `expired`.
- `sessions_left` : séances restantes d'une carte, `null` pour un abonnement.
- `offer` : la formule du catalogue, ou `null`. `kind` vaut `membership`, `pack`, `trial` ou `dropin`.

### `GET /api/v1/invoices`

Les 200 dernières factures et avoirs de l'adhérent, du plus récent au plus ancien : `{"data": [Invoice]}`.

```json
{ "id": 31, "kind": "invoice" | "credit_note", "number": "F2026-0031", "issued_at": "…", "total_incl_cents": 7900, "payment_method": "sepa", "reason": "", "lines": [ { "label": "…", "quantity": 1, "unit_incl_cents": 7900, "vat_rate": 0, "total_excl_cents": 7900, "total_vat_cents": 0, "total_incl_cents": 7900 } ] }
```

- `reason` : motif d'un avoir, vide pour une facture.
- `vat_rate` : taux de TVA en centièmes de pour cent (2000 pour 20 %).

### `GET /api/v1/invoices/{id}/pdf`

Le PDF de la facture (`application/pdf`).

## Actus

### `GET /api/v1/posts`

Les 50 dernières actus destinées à l'adhérent, les épinglées d'abord : `{"data": [Post]}`.

```json
{ "id": 4, "title": "…", "body": "…", "pinned": false, "created_at": "…", "author": Person | null, "class": { "id": 81, "title": "…", "starts_at": "…" } | null }
```

`body` est du texte brut, avec ses retours à la ligne.

## Hors de cette version

Ces fonctions restent dans l'espace adhérent web (`/espace`) :
- photos et galerie ;
- achat de formules et codes promo ;
- modification du profil et du mot de passe.
