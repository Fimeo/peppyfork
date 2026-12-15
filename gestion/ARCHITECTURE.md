# Architecture

Ce document décrit comment l'application est construite : le chemin d'une requête, les contrôles qui s'y appliquent, l'organisation du code et les conventions à suivre. Pour démarrer en local, voir [README.md](README.md) ; pour l'API adhérent, [API.md](API.md) ; pour les règles de contribution des agents, [AGENTS.md](AGENTS.md).

## Vue d'ensemble

Un back-office de box de CrossFit, plus un espace adhérent, servis par un seul binaire Go.

| Brique | Technologie |
| --- | --- |
| Serveur | Go, [Laravel for Go](https://laravel.com/go) v0.2 (`go.laravel.com`) |
| Base de données | PostgreSQL (migrations versionnées, schéma figé dans `database/schema`) |
| Cache, sessions, files d'attente, limites de débit | Redis |
| Interface | Inertia v3, React, TypeScript, Tailwind, construite par Vite Plus |
| Paiements en ligne | Stripe, derrière l'interface `billing.Provider` |
| E-mails | SMTP, envoyés par la file `emails` |

Une instance sert **toutes les box**, dans une seule base. Le détail est plus bas, dans [Plusieurs box dans une base](#plusieurs-box-dans-une-base). En résumé :

- chaque box a une ligne dans `box_settings` et un slug, qui est son sous-domaine ;
- chaque ligne de ses données porte son `box_id` ;
- PostgreSQL ne montre à une requête que les lignes de la box pour laquelle elle agit (row level security).

`models.Box(ctx)` lit la box du contexte, mise en cache 10 minutes (`models.ForgetBox` après une modification).

Le même binaire fait tourner les trois processus :

```bash
go run . serve                                # HTTP
go run . queue:work --queue emails,default    # jobs en file (e-mails, diffusions)
go run . schedule:work                        # tâches planifiées
```

```mermaid
flowchart LR
    subgraph Clients
        B[Navigateur<br/>back-office et espace adhérent]
        M[App mobile, Peppy+<br/>API /api/v1]
        S[Stripe<br/>webhooks]
    end
    subgraph Binaire Go
        H[serve]
        Q[queue:work]
        C[schedule:work]
    end
    B -- Inertia, session --> H
    M -- JSON, jeton bearer --> H
    S -- POST signé --> H
    H --> PG[(PostgreSQL)]
    H --> R[(Redis)]
    Q --> PG
    Q --> R
    C --> R
    H -- jobs --> R
    Q -- SMTP --> Mail[Serveur mail]
    H -- API --> ST[Stripe]
    Q -- API --> ST
```

## Les quatre portes d'entrée

`bootstrap/app.go` déclare les routes ; chaque porte a sa pile de middlewares.

| Porte | Fichier | Préfixe | Session et CSRF | Authentification | Réponses |
| --- | --- | --- | --- | --- | --- |
| Web | `routes/web.go` | aucun | oui | session (`auth.Session`) | pages Inertia, redirections avec toast |
| API adhérent | `routes/api.go` | `/api/v1` | non | jeton bearer (`auth.Via(tokens.User)`) | JSON |
| Webhooks | `routes/webhooks.go` (`Bare`) | aucun | non | signature du prestataire | JSON |
| Santé | option `Health` | `/up` | non | aucune | `200` avant tout middleware |

`/ready` (`handlers/readiness`) vérifie aussi PostgreSQL et Redis et répond `503` si l'un manque : c'est la route à donner au load balancer.

## Le chemin d'une requête web

```mermaid
sequenceDiagram
    autonumber
    participant N as Navigateur
    participant G as Middlewares globaux
    participant W as Groupe web
    participant R as Garde de route
    participant H as Handler
    participant A as Action
    participant DB as PostgreSQL

    N->>G: POST /abonnements/12/pause
    G->>G: proxies de confiance, en-têtes de sécurité, hôtes, CORS,<br/>méthode simulée, trim (sauf password, body), "" → nil
    G->>W: requête nettoyée
    W->>W: cookies chiffrés, session, CSRF (419 sinon)
    W->>W: auth.Session : utilisateur courant
    W->>W: inertia.Middleware : props partagées
    W->>R: auth.Authenticate (sinon → /connexion)
    R->>R: team.Staff puis team.Managers (403 sinon)
    R->>R: features.Require(flag) (404 si module coupé)
    R->>H: route trouvée
    H->>H: r.Validate[Form]() (422, erreurs renvoyées au formulaire)
    H->>A: actions.PauseSubscription(ctx, …)
    A->>DB: transaction, règles métier
    DB-->>A: écritures + historique (listeners)
    A-->>H: nil, Refusal ou erreur
    H-->>N: support.Outcome → retour avec toast, toast d'erreur ou page d'erreur
```

### 1. Middlewares globaux (toutes les portes)

0. **`tenancy.Identify`** (`tenancy/`), ajouté en tête dans `bootstrap/app.go` : trouve la box de la requête et la met dans le contexte (voir [Plusieurs box dans une base](#plusieurs-box-dans-une-base)). Il ne refuse rien, puisque `/up` n'a pas besoin de box : `tenancy.Require`, en tête des groupes web et API, répond `404` à une requête sans box.

Puis, fournis par le framework, dans cet ordre :

1. **Proxies de confiance** : retire les en-têtes `X-Forwarded-*` qui ne viennent pas d'un proxy déclaré.
2. **`SecurityHeaders`** : en-têtes de sécurité sur toutes les réponses.
3. **`TrustHosts`** : refuse les hôtes que l'application ne sert pas.
4. **`HandleCORS`** : répond aux requêtes cross-origin de l'API.
5. **`SpoofMethods`** : `PUT`, `PATCH`, `DELETE` depuis un formulaire HTML.
6. **`TrimStrings`** : supprime les espaces autour des champs, **sauf `password` et `body`** (remplacé dans `bootstrap/app.go` pour garder les mots de passe et les textes d'e-mail tels quels).
7. **`ConvertEmptyStrings`** : un champ vide devient `nil`, donc « absent » pour la validation.

### 2. Groupe web

1. **`EncryptCookies`** et **`StartSession`** (session dans Redis).
2. **`ValidateCSRFToken`** : toute requête autre que `GET`, `HEAD`, `OPTIONS` doit venir du même site (`Sec-Fetch-Site`) ou porter le jeton CSRF ; sinon `419`. Le client Inertia renvoie le jeton tout seul (cookie `XSRF-TOKEN`).
3. **`auth.Session[models.User]`** : retrouve l'utilisateur connecté ; `models.CurrentUser(ctx)` le donne ensuite partout, `nil` pour un visiteur.
4. **`inertia.Middleware`** : rend les pages et ajoute les **props partagées** (fonction `share` de `bootstrap/app.go`) :
   - `name`, `theme` (couleurs de la box, aussi sur la page de connexion), `online_payments` ;
   - si connecté : `auth.user` (id, nom, e-mail, rôle, `is_admin`), `box`, `features` (modules actifs), `tasks_due` pour l'équipe.

### 3. Gardes de route

Les groupes de `routes/web.go` empilent les gardes :

```mermaid
flowchart TD
    A[Requête web] --> P{Route publique ?}
    P -- "/connexion (RedirectIfAuthenticated)<br/>/essai (module prospects)<br/>/paiement-demo/* (URL signée)" --> OK1[Handler]
    P -- non --> AU{auth.Authenticate}
    AU -- visiteur --> L[Redirection /connexion]
    AU -- connecté --> RO{Rôle}
    RO -- adhérent --> MB[team.Members<br/>/espace/...]
    RO -- équipe --> ST[team.Staff<br/>coachs, admins, gérant]
    ST --> MG[team.Managers<br/>admins et gérant]
    MB --> F{features.Require}
    ST --> F
    MG --> F
    F -- module coupé --> N404[404]
    F -- actif --> OK2[Handler]
```

| Garde | Package | Laisse passer | Sinon |
| --- | --- | --- | --- |
| `auth.RedirectIfAuthenticated` | framework | les visiteurs | redirige l'utilisateur connecté |
| `auth.Authenticate` | framework | un utilisateur connecté | redirige vers `/connexion` (route nommée `login`) |
| `team.Members` | `team/` | rôle `member` | renvoie l'équipe vers `/` |
| `team.Staff` | `team/` | `owner`, `admin`, `coach` actifs (capacité `models.WorkAtBox`) | un adhérent en `GET` est renvoyé vers `/espace`, sinon `403` |
| `team.Managers` | `team/` | `owner`, `admin` (capacité `models.ManageBox`) | `403` |
| `features.Require(flag)` | `features/` | module activé pour la box | `404`, comme si la route n'existait pas |
| `middleware.ValidateSignature` | framework | URL signée valide | `403` |

Les routes de chaque rôle sont dans `memberRoutes`, `staffRoutes` et `managerRoutes` ; celles d'un module optionnel sont enveloppées dans `optional(route, features.X, …)`. Une route sans correspondance répond `404` (`route.Fallback`).

### 4. Contrôles dans le handler

Ce que les gardes de route ne savent pas juger se vérifie dans le handler ou l'action :

- **Validation** : `r.Validate[Form]()` lit le corps dans une struct dont la méthode `Rules()` déclare les règles (`rule.Required`, `rule.Max`, `rule.In(...)`, `rule.Exists("table", "colonne")`…). Un échec renvoie les erreurs au formulaire Inertia (`form.errors`) ou un `422` JSON pour l'API.
- **Liaison de modèle** : `model.FromRoute[models.X](r, "param")` charge l'enregistrement de l'URL, `404` s'il n'existe pas.
- **Capacités sur un objet** : `auth.Authorize(r, models.EditMemberNote(note))`, `models.EditTask`, `models.ManageStaff(cible)`, `models.ViewCoachHours(coachID)`. Ce sont des fonctions `auth.Ability[User]` rangées à côté du modèle ; un refus répond `403` avec son message.
- **Propriété** : un adhérent n'agit que sur ce qui est à lui. Les actions `Own…` (`OwnPerformance`, `CancelOwnBooking`…) renvoient `db.NotFoundError` sur l'objet d'un autre : `404`, sans révéler qu'il existe.
- **Ce que voit un coach** : les handlers qui montrent de l'argent passent `models.CurrentUser(r).IsAdmin()` aux fonctions de chargement, qui laissent de côté montants et IBAN pour les coachs.
- **Limites par route** : `.Limits(web.Limits{Uploads: …})` et `.Timeout(…)` pour les envois de photos (`support.PhotoLimits`, 5 minutes).
- **Limites de débit** (`go.laravel.com/rate`, compteurs dans Redis) :

| Où | Clé | Limite |
| --- | --- | --- |
| Connexion web | e-mail + IP | 5 par minute |
| Jeton API | e-mail + IP, puis compte seul | 5 par minute, 20 par heure par compte |
| Code de connexion API | e-mail, puis IP | 3 en 10 minutes et 1 par minute ; 20 par heure par IP |
| Formulaire d'essai public | IP | 5 par heure, 20 par jour |

### 5. Réponse

Un handler qui écrit finit par `support.Outcome(r, err, "message")` :

| Résultat de l'action | Web | API |
| --- | --- | --- |
| `nil` | retour à la page, toast `toast` (`support.Done`) | `2xx` JSON |
| `actions.Refusal` (règle métier) | retour à la page, toast `error` (`support.Refuse`) | `422` avec le message (`Refusal.StatusCode`) |
| `db.NotFoundError` | page `Error` en `404` | `404` |
| refus d'une capacité | page `Error` en `403` | `403` |
| autre erreur | page `Error` en `500`, journalisée | `500` |

## Le chemin d'une requête API

```mermaid
sequenceDiagram
    autonumber
    participant App as App adhérent
    participant API as /api/v1
    participant T as tokens.User
    participant H as Handler api/*
    participant A as Action

    App->>API: POST /api/v1/tokens (e-mail + mot de passe ou code)
    API-->>App: jeton en clair, une seule fois
    App->>API: GET /api/v1/classes, Authorization: Bearer …
    API->>API: features.Require(MemberAPI), sinon 404
    API->>T: auth.Via(tokens.User)
    T->>T: hash SHA du jeton, adhérent actif,<br/>moins de 90 jours sans usage (sinon supprimé)
    T-->>API: utilisateur ou 401
    API->>H: route (+ features.Require du module)
    H->>A: mêmes actions que le web
    A-->>H: résultat
    H-->>App: JSON via les présentateurs de handlers/api
```

- La box d'un appel API est l'en-tête `X-Box` (son slug), sinon le sous-domaine. Un jeton n'ouvre que sa box : cherché dans une autre, il n'existe pas (`401`).
- Seul le hash du jeton est stocké (`api_tokens.token_hash`) ; `last_used_at` est mis à jour au plus une fois par heure.
- Les jetons sont révoqués au changement de mot de passe, à la réinitialisation et à l'archivage ; l'adhérent voit et déconnecte ses appareils (`/devices`).
- Les **présentateurs** de `handlers/api/api.go` (`ClassOf`, `WorkoutOf`, `PerformanceOf`, `ProfileOf`…) choisissent les champs exposés : notes des coachs, tarifs internes et données d'équipe ne sortent jamais.
- L'API est documentée dans [API.md](API.md) et servie en OpenAPI sur `/api/v1/openapi.json` (`resources/openapi.json`) : toute modification de réponse met à jour les deux.
- `public/plus/` est Peppy+, une interface web adhérent alternative qui ne parle qu'à cette API.

## Les webhooks de paiement

`POST /webhooks/{provider}` (`handlers/paymentwebhooks`) :

1. répond `404` si aucun prestataire n'est actif ou si `{provider}` n'est pas le sien ;
2. lit au plus 1 Mo du corps ;
3. fait vérifier la signature par le prestataire (`Provider.ParseWebhook`), `400` sinon ;
4. trouve la box de l'événement (`actions.PaymentEventBox`) : avec Stripe Connect, celle dont le compte Stripe est `account` dans l'événement ; sinon, celle du sous-domaine. Un événement sans box est journalisé `Payment event ignored: no box.` et acquitté ;
5. traduit l'événement dans les termes de l'application et le passe à `actions.HandlePaymentEvent`, dans le contexte de cette box ;
6. journalise `Payment event handled.` et répond `{"received": true}`.

Aucune session, aucun jeton CSRF : la signature tient lieu d'authentification.

### Stripe Connect : chaque box encaisse sur son compte

Avec `STRIPE_CONNECT=true`, la clé `STRIPE_SECRET_KEY` est celle de la plateforme, et l'argent va au compte Stripe de chaque box (compte *Standard*, que le gérant possède et pilote dans son propre tableau de bord Stripe) :

1. Dans **Paramètres › Facturation**, le gérant (lui seul) clique « Relier un compte Stripe » : `actions.ConnectPaymentAccount` crée le compte (`POST /v1/accounts`, une seule fois par box grâce à la clé d'idempotence), enregistre `box_settings.stripe_account_id`, puis l'envoie sur le lien d'inscription Stripe (`/v1/account_links`).
2. Au retour (`GET /parametres/paiement-en-ligne`), `actions.RefreshPaymentAccount` relit le compte ; `box_settings.stripe_charges_enabled` passe à vrai quand Stripe accepte les paiements. L'événement `account.updated` tient ce drapeau à jour ensuite.
3. `actions.Payments(ctx)` donne le prestataire de la box : le compte de la box (chaque appel porte l'en-tête `Stripe-Account`) s'il encaisse, sinon `Offline` (paiement en ligne masqué, comme sans prestataire). Le code ne lit jamais `services.Payments` directement.

Un seul endpoint webhook, déclaré côté plateforme pour les événements des comptes connectés : son secret est `STRIPE_WEBHOOK_SECRET`. On passe par les liens d'inscription plutôt que par OAuth, qui exigerait une URL de retour déclarée par sous-domaine.

## Architecture interne

```mermaid
flowchart TB
    subgraph Entrées
        RW[routes/web.go]
        RA[routes/api.go]
        RH[routes/webhooks.go]
        SC[commands/schedule.go]
    end
    subgraph Adaptateurs
        HW[handlers/*<br/>web Inertia]
        HA[handlers/api/*<br/>JSON + présentateurs]
        HP[handlers/paymentwebhooks]
        J[jobs/]
    end
    subgraph Métier
        AC[actions/<br/>règles, refus, transactions]
    end
    subgraph Socle
        MO[models/<br/>modèles, scopes, capacités]
        BI[billing/<br/>Provider, Stripe, Offline]
        SV[services/]
        MA[mails/]
        LI[listeners/<br/>historique, factures]
        FE[features/]
        TE[team/]
    end
    RW --> HW
    RA --> HA
    RH --> HP
    SC --> J
    HW --> AC
    HA --> AC
    HP --> AC
    J --> AC
    AC --> MO
    AC --> BI
    AC --> MA
    SV -.choisit.-> BI
    MO -.événements de modèle.-> LI
    RW -.gardes.-> TE
    RW -.gardes.-> FE
    RA -.gardes.-> FE
```

**Règle principale : une seule couche métier.** Les règles (qui peut réserver, quand un WOD est dévoilé, comment se calcule un prorata, quand relancer un impayé) vivent dans `actions/`. Les handlers web, les handlers API, les jobs et les commandes sont des adaptateurs minces : ils valident l'entrée, appellent une action et présentent le résultat. Quand un parcours adhérent existe sur le web et dans l'API, les deux appellent la même action.

### Les packages

| Package | Rôle | Conventions |
| --- | --- | --- |
| `bootstrap/` | Assemble l'application : routes, middlewares, props partagées, drivers, migrations, seeders, modules, commandes, planning, listeners, jobs, services | Point d'entrée unique, appelé par `main.go` |
| `routes/` | Déclare les routes et leurs gardes | URL en français (`/adherents`, `/programmation/jours/{day}`), un groupe par rôle, `optional(...)` pour un module |
| `handlers/` | Un package par ressource (une centaine) | Verbes CRUD (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`) ; une opération qui n'entre pas dans ces verbes devient une sous-ressource (`subscriptionpauses.Store` plutôt que `subscriptions.Pause`) |
| `handlers/support/` | Aides partagées par les handlers web | `Outcome`, `Done`, `Refuse`, fuseau de la box (`Location`, `At`, `WeekStart`), CSV, photos |
| `handlers/api/` | API adhérent | Un package par ressource + `api.go` pour les présentateurs |
| `actions/` | Règles métier, par domaine (`bookings.go`, `subscriptions.go`, `dunning.go`, `programming.go`…) | Fonctions `(ctx, …)` ; refus utilisateur avec `refuse("…")` ; plusieurs écritures dans `db.Transaction` ; l'heure via `date.Now(ctx)` pour que les tests la contrôlent |
| `models/` | Modèles, scopes de requête, capacités d'autorisation, `CurrentUser`, `Box` | Tags `db:",default"` pour les colonnes à valeur par défaut, `db.JSON[T]` pour le JSONB, `date.Date` pour les jours sans heure ; capacités `auth.Ability[User]` à côté du modèle qu'elles protègent |
| `billing/` | Interface `Provider` et ses implémentations (`Stripe`, `Offline` pour la démo) | Le reste de l'application n'appelle jamais Stripe directement |
| `services/` | Services construits au démarrage (`services.From(ctx).Payments`) | Choix du prestataire par `PAYMENT_PROVIDER` |
| `features/` | Catalogue des modules optionnels, `On`, `Of`, `Require` | Un module coupé répond `404` ; `Requires` déclare les dépendances (codes de connexion → API) |
| `tenancy/` | Plusieurs box dans une base : `Identify` / `Require` (middlewares), `Driver` (pilote PostgreSQL qui pose `app.box_id`), `With`, `ID`, `Each`, `Named`, `Key` | Une clé de cache ou de limite de débit qui dépend de la box passe par `tenancy.Key(ctx, …)` |
| `team/` | Gardes par rôle | `Staff`, `Managers`, `Members` |
| `listeners/` | Réactions aux événements de modèle, dans la même transaction | Historique (`audited[...]`, colonnes sensibles masquées), facture à chaque paiement payé, avoir à chaque paiement annulé |
| `jobs/` | Jobs en file et jobs planifiés | Les e-mails passent par la file `emails` (4 essais) |
| `commands/` | Commandes console (`boxes`, `box:create`, `features`, `features:on`, `features:off`, avec `--box <slug>`) et planning | Planning sur un seul runner (`OnOneRunner`) |
| `mails/` | Transport SMTP et e-mails à gabarit | Textes modifiables par la box dans `actions/emails.go` (`DefaultTemplates`) |
| `database/` | Migrations, seeders (démo, essentiels), factories, schéma figé | Migrations en avant seulement, nommées par date, déclarées dans `migrations.All` |
| `resources/js/` | Interface Inertia | Voir plus bas |
| `tests/feature/` | Tests HTTP et de composants | `tests.New(t)`, aides `newBox`, factories, faux sous-systèmes |

### Rôles

| Rôle | Accès |
| --- | --- |
| `owner` (gérant) | tout, y compris les comptes des admins |
| `admin` (accueil) | tout sauf le compte du gérant et ceux des autres admins |
| `coach` | planning, appel, programmation, ventes, ses heures ; ni montants ni IBAN des adhérents |
| `member` (adhérent) | son espace `/espace/...` et l'API |

### Tâches planifiées

Déclarées dans `commands/schedule.go`, chacune sur un seul runner. Le planificateur ne connaît pas de box : le `Handle` de chaque job fait le travail de chaque box l'une après l'autre (`tenancy.Each`), et l'échec d'une box n'arrête pas les autres. Un job mis en file pendant une requête garde la box de la requête.

| Heure | Job | Ce qu'il fait |
| --- | --- | --- |
| 02:40 | `PurgePersonalData` | efface les codes de connexion expirés et le texte des e-mails de plus de deux ans |
| 03:30 | `IssueMissingInvoices` | facture les paiements payés restés sans facture |
| 04:00 | `GenerateClasses` | remplit le planning sur 4 semaines depuis les modèles de semaine |
| 05:00 | `ExpireSubscriptions` | termine les formules échues, reprend les pauses finies, prévient les adhérents dont la formule finit dans 7 jours |
| 05:15 | `CreateFollowUpTasks` | crée les tâches de suivi (adhérents absents, formules qui finissent) |
| 05:30 | `BillMemberships` | crée l'échéance mensuelle des abonnements que le prestataire ne facture pas lui-même (SEPA saisi à l'accueil, virement, espèces) |
| 06:00 | `DebitDuePayments` | demande au prestataire de prélever les échéances SEPA dues ; le résultat arrive par webhook |
| 08:30 | `FollowUpFailedPayments` | envoie les relances d'impayés, étape par étape |
| 09:00 | `RunReminders` | relances d'inactivité, anniversaires, campagnes |
| toutes les heures, à :10 | `MarkMissedClasses` | marque absents ceux qui n'ont pas pointé à un cours terminé |

### Plusieurs box dans une base

```mermaid
flowchart LR
    R[Requête] --> I{tenancy.Identify}
    I -- "API : en-tête X-Box" --> B[(box_settings<br/>par slug)]
    I -- "sous-domaine lyon.peppy.fr" --> B
    I -- "aucun (hors production)" --> F[première box]
    B --> C["ctx : log box=2"]
    F --> C
    C --> Q[Requêtes SQL du handler,<br/>des actions, des listeners]
    Q --> D[tenancy.Driver]
    D -- "set_config('app.box_id', '2')<br/>si la connexion agissait pour une autre box" --> PG[(PostgreSQL<br/>policy box_isolation)]
    C -. "jobs mis en file" .-> J[Job : même box]
```

**Trouver la box.** `tenancy.Identify` cherche, dans cet ordre :

1. l'en-tête `X-Box` d'un appel API ;
2. le sous-domaine, sous `TENANCY_DOMAIN` (`lyon.peppy.fr` → box `lyon`) ;
3. la box par défaut `TENANCY_DEFAULT_BOX`. Hors production, une requête qui ne nomme aucune box agit pour la première, comme `localhost` en développement.

Une box inconnue répond `404`. La box est rangée dans les valeurs de log du contexte (`log.With(ctx, "box", id)`), donc :

- chaque ligne de log la porte ;
- un job mis en file la garde ;
- la session, l'authentification et le partage Inertia la voient.

**Isoler ses données.** Les 34 tables de données d'une box portent un `box_id`. Ce sont toutes les tables sauf `box_settings` et les tables du framework : sessions, cache, jobs, features, migrations.

- **Pilote.** `tenancy.Driver` remplace le pilote PostgreSQL. Avant chaque requête SQL, il compare la box du contexte à celle de la connexion. Si elles diffèrent, il pose `app.box_id` avec `set_config` (une seule fois par changement de box sur une connexion). Un rollback oublie la valeur, puisqu'il l'annule.
- **Policies.** Chaque table a la policy `box_isolation`, en `FORCE ROW LEVEL SECURITY` : `box_id = nullif(current_setting('app.box_id', true), '')::bigint`. Une requête ne voit, ne modifie et ne supprime que les lignes de sa box, et ne peut pas écrire de ligne pour une autre. Cela vaut pour les jointures, le SQL brut et les jobs.
- **Requêtes sans box.** Une requête sans box ne voit rien et ne peut rien écrire.
- **Valeur par défaut.** `box_id` a pour valeur par défaut la box de la connexion : les modèles n'ont pas de champ `BoxID` à remplir.
- **Unicité par box.** Ce qui était unique l'est maintenant dans sa box : e-mail des comptes, clés des gabarits, noms d'exercices, codes promo, clés des tâches automatiques, séance du jour.

**Rôle de base de données.** La row level security ne s'applique pas à un superutilisateur ni à un rôle `BYPASSRLS`. L'application doit se connecter avec un rôle qui n'est ni l'un ni l'autre, par exemple le propriétaire des tables avec `CREATEDB` pour les tests. `TestEveryBoxTableIsGuarded` vérifie le rôle et que chaque table a son `box_id` et sa policy.

**Ce qui dépend de la box sans être en base :**

- clés de cache et de limite de débit (`tenancy.Key`) ;
- liens absolus des e-mails, vers le sous-domaine de la box (`actions.BoxURL`) ;
- modules optionnels, déjà rangés par box.

Un lien signé est fabriqué pendant une requête, donc sur l'hôte de la box.

**Ouvrir une box.** Lancer `go run . box:create --slug lyon --email … --prenom … --nom … CrossFit Lyon` (`actions.OpenBox`). La commande crée :

- la box ;
- ses gabarits d'e-mail, son catalogue d'exercices, sa bibliothèque de séances et ses règles de relance ;
- le compte du gérant, qui reçoit son mot de passe par e-mail.

`go run . boxes` liste les box.

### Historique et données sensibles

- Toute création, modification et suppression des modèles listés dans `listeners/listeners.go` est écrite dans l'historique, dans la même transaction. Mots de passe, IBAN, BIC, références de paiement et corps des notes sont masqués : l'historique dit qu'ils ont changé, jamais leur valeur.
- Les journaux (`log/slog`) ont un message fixe suivi de champs `snake_case`, sans e-mail, IBAN ni jeton.
- Les mots de passe provisoires partent chiffrés avec l'e-mail et ne sont jamais enregistrés dans l'historique des e-mails.

## Interface (resources/js)

| Dossier | Contenu |
| --- | --- |
| `pages/` | Une page Inertia par écran, rangée par domaine (`Members/`, `Programming/`, `MySpace/`…) ; le nom rendu par le handler (`inertia.Render("Programming/Day", …)`) est le chemin du fichier |
| `layouts/` | `AppLayout` (équipe, menus selon rôle et modules) et `MemberLayout` (espace adhérent) |
| `components/` | Composants partagés entre pages (formulaires d'adhérent, médias, vue d'un WOD…) |
| `lib/` | `types.ts` (miroir des JSON des modèles), `ui.tsx` (boutons, icônes, modales), `features.ts` (`useFeatures`), `format.ts`, `confirm.tsx` (`ask`), `help.ts` (parcours de l'aide), `workout.ts` |

Conventions :

- Formulaires avec `useForm` d'Inertia ; les erreurs de validation arrivent dans `form.errors`, les toasts dans les props flash `toast` et `error`.
- Afficher ou masquer selon le module : `const has = useFeatures(); has('programming')`. Le serveur reste la référence : une route de module coupé répond `404` quoi que montre l'interface.
- Interface **responsive** : chaque écran est vérifié sur un téléphone (390 px), il n'y a pas d'application mobile pour l'équipe.
- Textes en français, tutoiement côté adhérent.
- Formatage : `npx vp fmt <fichiers>` sur les fichiers modifiés seulement (4 espaces, apostrophes simples, 120 colonnes) ; `npm run types:check` avant chaque commit.

## Conventions Go

- Lire la documentation du framework installé (`go.laravel.com@v0.2.0/docs`) plutôt que supposer une API venue de Laravel PHP.
- Code direct et idiomatique : noms du domaine, fonctions courtes, pas de couche d'abstraction spéculative. Commentaires rares, pour un « pourquoi » non évident.
- Un nouveau module optionnel : un `define("nom")` et une entrée dans `features.Catalogue`, des routes dans `optional(...)`, le contrôle `has('nom')` côté interface.
- Une nouvelle règle métier : dans `actions/`, appelée par le web et l'API ; un refus destiné à l'utilisateur avec `refuse(...)`.
- Une nouvelle autorisation sur un objet : une fonction `auth.Ability[User]` dans `models/`, appelée avec `auth.Authorize`.
- Une nouvelle table de données d'une box : un `box_id` (référence `box_settings`, valeur par défaut la box de la connexion), `enable` + `force row level security` et la policy `box_isolation`, comme dans `2026_12_18_100000_share_the_database_between_boxes.go` ; une contrainte d'unicité commence par `box_id`. Une migration qui touche aux données le fait box par box (`tenancy.Each`).
- Une modification de schéma : une nouvelle migration datée, déclarée dans `database/migrations/migrations.go`, jamais la modification d'une migration publiée.
- `gofmt -w .` et `go vet ./...` avant chaque commit.

## Tests

- Tests HTTP dans `tests/feature/` : `tests.New(t)` agit pour la première box ; `tests.InBox(client, id)` pour une autre (ses requêtes et son `Context()`), `tests.NewBrowser(client)` garde la box ; `client, manager := newBox(t)` agit en gérant ; `client.ActingAs(&user)` change d'utilisateur ; `client.TravelTo(t)` fixe l'heure.
- Données par factories (`client.Create(factories.ClassType)`) et aides du domaine (`typedClass`, `newWorkout`, `subscribedMember`).
- Assertions sur la base (`AssertDatabaseHas`), les props Inertia (`AssertProp`, `AssertInertiaMatches`) et les toasts (`AssertFlash("toast", …)`, `AssertFlash("error", …)`).
- Sous-systèmes simulés (`queuetest`, `mailtest`) ; jobs et listeners testés directement.
- `go test -count=1 ./...` doit passer avant chaque commit.
