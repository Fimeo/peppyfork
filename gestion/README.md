# Chalk

Chalk est le logiciel de gestion des box de CrossFit : back-office d'une box pour le gérant, l'accueil et les coachs. Il s'utilise sur ordinateur, tablette et téléphone.

- **Backend :** Go avec [Laravel for Go](https://laravel.com/go), PostgreSQL, Redis (cache, sessions, files d'attente).
- **Frontend :** Inertia, React, TypeScript et Tailwind, avec l'identité visuelle de Chalk (chaque box y met son nom, son logo et ses couleurs).

L'architecture (chemin d'une requête, middlewares et gardes, packages, conventions) est décrite dans [ARCHITECTURE.md](ARCHITECTURE.md).

## Démarrer en local

Prérequis : Go 1.27+, Node 22+, Docker (pour Postgres, Redis et Mailpit).

```bash
cd gestion
docker compose up -d                 # Postgres, Redis, Mailpit
cp .env.example .env
go run . key:generate                # APP_KEY
npm install && npm run build         # front (ou `npm run dev` en développement)
go run . migrate:fresh --seed        # schéma + box de démo complète
go run . serve                       # http://localhost:8000
```

Dans deux autres terminaux :

```bash
go run . queue:work --queue emails,default   # envoie les e-mails (relances, confirmations…)
go run . schedule:work                       # tâches planifiées (voir plus bas)
```

Les journaux passent par `log/slog`. Chaque message est une phrase fixe, suivie de champs `snake_case` (`event_type`, `subscription_id`…), et ne contient jamais d'e-mail, d'IBAN ni de jeton. Utilisez `LOG_FORMAT=json` en production. Les mots de passe provisoires ne sont jamais enregistrés dans l'historique des e-mails : ils partent chiffrés avec le message et ne sont ajoutés qu'au moment de l'envoi.

### Supervision

- `GET /up` répond 200 dès que le serveur a démarré ; `GET /ready` vérifie aussi PostgreSQL et Redis et répond 503 si l'un manque. Pointez le load balancer sur `/ready`.
- Journaux : `LOG_FORMAT=json` en production, `LOG_LEVEL=info`. Les événements métier ont un message fixe : `Sign-in refused.`, `API sign-in refused.`, `API token issued.`, `API device signed out.`, `Login code sent.`, `Login code refused.`, `Payment refunded.`, `Payment event handled.`, `Member personal data erased.`, ainsi qu'un résumé par tâche planifiée.
- Traces OpenTelemetry : renseignez `OTEL_SERVICE_NAME` (par ex. `gestion`) et `OTEL_EXPORTER_OTLP_ENDPOINT` (ou `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` et ses en-têtes pour Sentry, voir `.env.example`). `OTEL_TRACES_SAMPLER=parentbased_traceidratio` et `OTEL_TRACES_SAMPLER_ARG=0.1` limitent le volume ; `OTEL_SDK_DISABLED=true` coupe tout.

### Données personnelles

- Les jetons de l'API sont révoqués au changement ou à la réinitialisation du mot de passe et à l'archivage, et expirent après 90 jours sans usage. L'adhérent voit et déconnecte ses appareils (`/api/v1/devices`).
- Depuis la fiche adhérent, un gérant exporte toutes ses données (JSON) et, une fois le compte archivé, efface ses données personnelles : factures et paiements restent, sans nom ni coordonnées.
- Chaque nuit, les codes de connexion expirés et le texte des e-mails de plus de deux ans sont effacés. Les coachs ne voient ni les coordonnées bancaires ni les montants des adhérents.

Avec `MAIL_MAILER=log`, les e-mails sont écrits dans la sortie du worker. Avec `MAIL_MAILER=smtp`, ils partent vers Mailpit, consultable sur http://localhost:8025.

### Comptes de démo

Tous les comptes ont le mot de passe `demo1234`.

| Compte | Rôle |
| --- | --- |
| `gerant@demo.fr` | Gérant : accès complet |
| `accueil@demo.fr` | Admin / accueil : accès complet sauf la gestion des gérants |
| `coach@demo.fr`, `ines@demo.fr`, `jordan@demo.fr` | Coachs |
| `adherent@demo.fr` | Léa, adhérente « 3 séances / semaine » : espace adhérent (tous les adhérents de démo ont aussi `demo1234`) |

La box de démo s'appelle « CrossFit Les Docks » (Lyon). Elle contient :

- 64 adhérents ;
- 6 semaines d'historique et 4 semaines de planning à venir ;
- des abonnements actifs, impayés et bientôt terminés ;
- les factures de tous les paiements encaissés, et les mentions légales de la box ;
- une boutique avec du stock ;
- la programmation de deux semaines : celle-ci publiée aux adhérents, la suivante préparée pour les coachs ;
- des perfs et scores de WOD pour les adhérents, et des photos de séances (`go run . db:seed performances` et `go run . db:seed media` pour les ajouter à une base déjà remplie) ;
- le temps de travail des coachs ;
- des prospects à chaque étape du pipeline, dont les séances d'essai ;
- un cours complet demain à 18 h, avec une liste d'attente ;
- des notes de suivi (dont une blessure épinglée), des tâches pour l'équipe et les absences du dernier mois (`go run . db:seed followup` pour les ajouter à une base déjà remplie) ;
- de quoi illustrer chaque parcours de l'aide : pointages QR, géolocalisation et accueil, annulations tardives, une formule en pause, des e-mails envoyés à Léa, deux appareils connectés à l'API et un adhérent archivé (`go run . db:seed journeys`).

`go run . migrate:fresh --seed` remet la démo à zéro.

### Page Aide

`/aide` (équipe) et `/espace/aide` (adhérents) listent les parcours pas à pas, filtrés selon le rôle et les fonctionnalités allumées. Les textes sont dans `resources/js/lib/help.ts`, les captures dans `public/aide/`. Pour les refaire après un changement d'écran, sur une démo fraîche servie en local : `npm run help:captures` (`APP_URL` pour une autre adresse).

Sept parcours ont aussi une démo interactive ([openshowcase](https://github.com/rustrak/openshowcase)) : le bouton « Voir la démo » la joue dans la page, et l'on avance en cliquant sur les points lumineux. Chaque démo est décrite par un scénario `demos/<parcours>.flow.json` (clics, saisies, bulles et zooms), rejoué dans un Chromium sans écran par l'enregistreur, puis exporté dans `public/demos/`. Pour les refaire, sur une démo fraîche servie sur `localhost:8000` (les scénarios réservent, vendent et publient pour de vrai) : `npm run help:demos`, ou `npm run help:demos -- boutique` pour une seule. Le script connecte lui-même les comptes de démo ; les enregistrements bruts restent dans `storage/framework/demos/`.

### Tests

```bash
go test ./...        # tests fonctionnels (base Postgres de test isolée)
npx tsc --noEmit     # typage du front
```

## Fonctionnalités

| Domaine | Ce qu'on peut faire |
| --- | --- |
| **Tableau de bord** | Adhérents actifs, encaissements du mois, remplissage de la semaine, impayés, cours du jour, adhérents à relancer, fins d'abonnement |
| **Planning** | Vue semaine (grille sur ordinateur, liste par jour sur téléphone), filtre par coach. Créer, modifier ou annuler un cours, avec e-mail aux inscrits et séance recréditée. Planning type hebdomadaire et génération automatique des cours. Un changement du planning type peut s'appliquer aux séances déjà générées, sauf à celles modifiées à la main, en prévenant les inscrits des séances déplacées. Retirer un créneau retire ses séances à venir sans inscrit. Cours ponctuels hors cycle. Types de cours avec couleurs |
| **Cours** | Jauge, horaire, coach modifiables sur une seule séance, même du cycle (« Créneau hebdo », « Ponctuel », « Modifiée à la main »). Une séance déplacée prévient par e-mail ses inscrits et sa liste d'attente (case décochable). Inscrire un adhérent. Inscription forcée qui ignore la jauge, l'abonnement et le quota. Drop-in et séance d'essai, toujours rattachés à un compte avec un téléphone (création du compte à la volée ou compte existant). Jauge +/−, qui fait entrer automatiquement la liste d'attente. Liste d'attente avec « Faire entrer » : à chaque place libérée, l'éligibilité de la personne est revérifiée (formule valide, séances restantes, quota), sinon la place va au suivant. Présences et absences. Désinscription par l'équipe, non décomptée par défaut (case « Compter comme annulation tardive »). Une annulation tardive de l'adhérent décompte la séance et compte dans son quota, si la box l'a activé. WOD du jour |
| **Programmation** | Une séance par jour et par type de cours : la séance CrossFit du jour sert à tous les créneaux CrossFit, l'Hyrox et le Pilates ont la leur. Un cours précis peut avoir sa propre séance, à part. Éditeur de journée (`/programmation/jours/{jour}`) qui montre tous les types de cours du jour et leurs créneaux. Séance écrite en texte libre, en blocs (échauffement, mobilité, skill, force, haltéro, WOD, accessoires, retour au calme). Macros : format (For Time, AMRAP, EMOM, Tabata, Chipper, Intervalles…), time cap, lignes toutes faites (21-15-9, 5 × 5 @ 75 %…), structures de séance et benchmarks. Notes coachs jamais montrées aux adhérents. Visibilité : brouillon, coachs, ou adhérents (à partir de l'heure réglée dans les paramètres). Copie d'une semaine, publication de la semaine en un clic, vue **Tableau** plein écran / imprimable à recopier au tableau ou à projeter, avec les photos de la séance |
| **Photos** | Photos sur une séance (démos de mouvements, tableau) ou sur un cours, envoyées par l'équipe ou par les adhérents, compressées dans le navigateur avant l'envoi. On peut identifier les personnes présentes. Elles remontent sur le WOD du jour. Galerie par jour et par type de cours (`/galerie`, `/espace/galerie`), avec l'onglet « Mes photos » pour l'adhérent. Pas de vidéo pour l'instant |
| **Espace adhérent** (`/espace`) | Planning publié selon le réglage de la box, réservation, réservation et annulation (annulation tardive signalée), liste d'attente, compteur de séances et de réservations, WOD et liste des inscrits si la formule le permet, mes prochains cours, mes formules, changement de mot de passe (qui déconnecte les autres appareils), actus de la box, perfs et records, pointage, achat en ligne de formules, drop-ins et séance d'essai (onglet « Formules »), mes factures et avoirs en PDF. |
| **Performances** | Catalogue de mouvements et benchmarks (`/mouvements`) : charge, temps, répétitions, distance, rounds, calories. L'adhérent note ses perfs (RX ou adapté), ses records sont calculés automatiquement, avec une courbe d'évolution par mouvement. Score du WOD du jour quand le coach lui donne un type de score, avec un classement visible si la formule montre les inscrits. Onglet « Performances » sur la fiche adhérent, où un coach peut noter une perf pour un athlète |
| **Absences** | Un adhérent inscrit qui ne vient pas est marqué absent par l'équipe, ou automatiquement s'il n'a pas pointé à la fin du cours, seulement si la box demande aux adhérents de valider leur présence à chaque cours (option du pointage, désactivée par défaut : sinon c'est le coach qui fait l'appel). Pénalités réglables dans Paramètres : séance décomptée (carte et quota, comme avant) ou rendue, frais d'absence (un paiement à encaisser), suspension des réservations pendant N jours après X absences en Y jours (une réservation forcée par l'accueil passe quand même). E-mail « Absence à un cours réservé », désactivable. L'adhérent voit ses absences récentes et sa suspension dans son espace. L'équipe lève une pénalité depuis la fiche (séance rendue, frais impayés annulés, suspension levée si le seuil n'est plus atteint). Repasser l'adhérent « présent » annule l'absence |
| **Pointage** | Réglable dans Paramètres. QR code affiché à l'entrée (`/checkin/affiche`), renouvelé toutes les 5 minutes, ou bouton « Je suis là » par géolocalisation (rayon autour de la box, HTTPS requis en production). L'adhérent pointe pour un cours dont la fenêtre est ouverte, y compris le suivant pendant que le cours en cours n'est pas fini, peut réserver et pointer sur place, et réserver un cours plus tard dans la journée. La page du cours montre qui a pointé, quand et comment Pensé pour téléphone |
| **Adhérents** | Recherche et filtres (actifs, impayés, inactifs, sans formule…). Création de compte avec e-mail de bienvenue et mot de passe provisoire. Adresse, téléphone, contact d'urgence, certificat médical. IBAN avec contrôle de la clé et mandat SEPA. Réinitialisation du mot de passe, e-mail direct. Archivage, qui annule les réservations à venir (la liste d'attente en profite) et met fin aux formules le jour même, y compris chez le prestataire et pendant un engagement. Statistiques de fréquentation et historique |
| **Prospects** | Formulaire public de séance d'essai (`/essai`, sans compte, aux couleurs de la box) : prénom, nom, e-mail, téléphone, niveau, objectif, choix d'un créneau parmi les cours à venir ouverts aux essais (réglage par type de cours) et pas complets, consentement. Protégé par un champ piège et une limite de demandes par connexion. Il crée le prospect et, si un créneau est choisi, la séance d'essai sur un compte avec téléphone, puis envoie un e-mail de confirmation (modèle « Demande d'essai reçue ») et prévient les gérants et admins (modèle « Nouveau prospect »), deux modèles désactivables. Page « Prospects » (`/prospects`) : pipeline nouveau, contacté, essai réservé, essai fait, converti, perdu (avec la raison), compteurs et filtres par statut, source (formulaire, accueil, réseaux, parrainage, autre) et responsable, notes, prochaine relance et liste des relances du jour. Création à l'accueil, réservation d'un essai et ouverture du compte depuis la fiche. Le prospect avance tout seul : essai réservé (aussi depuis la page du cours), essai fait quand la présence est notée, converti à sa première formule (hors formule d'essai). Lien à partager et bouton à coller sur le site dans Paramètres |
| **Notes de suivi** | Notes de l'équipe sur la fiche adhérent (blessure, objectif, échange à l'accueil), avec auteur et date, visibles par toute l'équipe ou par les gérants seulement (et leur auteur). Une note épinglée s'affiche en alerte sur les cours de l'adhérent. Modifiables et supprimables par leur auteur ou un gérant, tracées dans l'historique |
| **Tâches** (`/taches`) | Liste de l'équipe : titre, détails, échéance, personne responsable, adhérent concerné, à faire / fait. Vues « Mes tâches » (les miennes, plus celles sans responsable pour un gérant), « Toutes », « En retard », « Faites », avec un compteur dans le menu. Création depuis la fiche adhérent. Chaque matin, une tâche est créée (une seule fois) pour un abonné qui n'est pas venu depuis 14 jours et pour une formule qui se termine dans les 7 jours sans renouvellement |
| **Abonnements** | Formules illimitées, cartes de N séances, abonnements à durée. Règles de réservation par formule : X séances par semaine ou par mois, X réservations à l'avance en même temps, WOD visible ou non, liste des inscrits visible ou non (l'accueil peut toujours forcer). Engagement, prix personnalisé. Frais d'inscription à la discrétion de l'accueil : proposés pour un premier abonnement, modifiables ou offerts. Une formule qui a des abonnés évolue par nouvelle version : la nouvelle est proposée aux nouveaux adhérents, les abonnés actuels gardent l'ancienne (tarif et règles), qui reste attribuable à la main comme tarif spécial. On peut aussi corriger une formule pour tout le monde, sans toucher au tarif de chacun. Pause (qui prolonge la fin), résiliation, lien de paiement pour les formules réglées en ligne. Échéance au choix de la box : date anniversaire, ou le 1er du mois avec un premier mois au prorata |
| **Vente en ligne** | Onglet « Formules » de l'espace adhérent (`/espace/formules`) : l'adhérent achète une formule marquée « Vendable en ligne », un drop-in sur un cours qui a de la place (14 jours à venir au plus, dans le planning publié), ou sa séance d'essai s'il n'en a jamais eu. Prix du drop-in et de l'essai dans Paramètres ; un essai gratuit est réservé tout de suite. Le paiement passe par le lien de paiement habituel (prestataire ou mode démo). Une formule reste « en attente » jusqu'au paiement ; un cours acheté est réservé au moment où le paiement est confirmé, même s'il s'est rempli entre-temps, et un achat repris remplace l'ancien resté impayé |
| **Codes promo** | Gérés par le gérant et l'accueil (`/formules/codes-promo`) : pourcentage ou montant fixe, dates de validité, nombre d'utilisations maximum, une fois par adhérent, réservé à un premier abonnement (hors essai et drop-in), limité à certaines formules (et à leurs nouvelles versions) ou valable pour toutes, actif ou non. La réduction porte sur le premier paiement de la formule (le premier mois d'un abonnement, hors frais d'inscription). L'adhérent saisit le code avant de payer et voit le prix réduit ; l'accueil peut aussi l'appliquer en ajoutant une formule. Le code et la remise sont gardés sur l'abonnement, et le libellé du paiement le mentionne. Seuls les abonnements payés comptent comme utilisations |
| **Paiements** | Liste filtrable, encaissement à l'accueil d'un impayé (CB, espèces, chèque, virement), sans changer le mode de paiement de la formule (le prélèvement SEPA reste la règle), marquage payé ou refusé. Export CSV pour la comptabilité : une ligne par article vendu ou par formule, avec le client (adhérent ou client de passage), la nature (boutique, abonnement, formule, séance), les dates d'échéance et d'encaissement, le moyen, le prestataire et sa référence pour le rapprochement bancaire. Remboursement total ou partiel avec avoir. Chaque paiement affiche sa facture et ses avoirs, et un paiement refusé son étape de relance (J+N, relance 2/3, réservations suspendues) |
| **Facturation** (`/factures`) | Chaque paiement encaissé (abonnement, frais d'inscription, drop-in, essai, boutique, paiement saisi à la main, en ligne ou à l'accueil) reçoit sa facture au moment où il passe « payé », quel que soit le chemin. Numéro par box et par année, sans trou ni réutilisation (`F-2026-00042`), attribué dans la même transaction que le paiement. Mentions légales : raison sociale, adresse, SIRET, forme juridique, n° de TVA ou « TVA non applicable, art. 293 B du CGI », taux de TVA par ligne (services et boutique), totaux HT, TVA et TTC. Une facture émise ne change plus jamais (refusé aussi par la base). Avoirs (`A-2026-00003`) qui citent leur facture, totaux ou partiels (répartis entre les taux de TVA), émis à l'annulation d'une vente, au remboursement, à l'annulation ou à la remise en attente d'un paiement payé. PDF téléchargeable depuis le paiement, la fiche adhérent, la liste des factures et l'espace adhérent (« Mes factures », seulement les siennes). Envoi par e-mail avec le PDF joint, à la main ou automatique. Export comptable CSV des factures et avoirs d'une période, une ligne par taux de TVA, avoirs en négatif |
| **Relance des impayés** | Étapes réglables dans Paramètres → Facturation & relances (par défaut J+3, J+7 et J+14), chacune avec son modèle d'e-mail modifiable et désactivable. Chaque étape n'est envoyée qu'une fois par refus ; un paiement trouvé en retard de plusieurs étapes ne reçoit que la dernière ; un nouveau refus repart de zéro. Suspension optionnelle des nouvelles réservations quand un paiement reste refusé plus de N jours : l'adhérent voit pourquoi dans son espace, la suspension se lève dès le règlement, l'accueil peut toujours forcer l'inscription |
| **Boutique & stock** | Caisse tactile. Chaque vente est rattachée à un adhérent, ou à un client de passage nommé, et à son paiement. Le client peut être corrigé après coup, et les achats apparaissent sur la fiche de l'adhérent. Vente sur le compte d'un adhérent, annulation qui remet le stock. Produits ajoutés, modifiés et retirés : un produit déjà vendu est archivé, et peut être remis en vente ; sinon il est supprimé. Suivi du stock désactivable par produit (café, location…). Prix d'achat et marge (prix plafonnés à 10 000 €). Entrées, pertes et inventaire. Alerte de stock bas par e-mail |
| **Communication** | Feed de la box, visible dans l'espace adhérent (« Actus ») et envoyé par e-mail si on le souhaite, avec une audience au choix : tout le monde, abonnés actifs, inscrits d'un cours, anciens adhérents. Un modèle d'e-mail désactivé bloque les envois manuels avec un message d'erreur. Modèles d'e-mails modifiables avec variables. Campagnes (actifs, inactifs, impayés, par formule, équipe). Relances automatiques : absence prolongée, fréquence en baisse, fin d'abonnement, suivi d'essai, anniversaire. Aperçu des personnes ciblées avant l'envoi |
| **Équipe** | Rôles gérant, admin et coach. Taux horaire, couleur. |
| **Temps de travail** | Heures de cours calculées automatiquement à partir du planning, plus les autres heures saisies à la main (réunions, ménage…). Total par coach et par période, montant, remplissage moyen, export CSV. Un coach ne voit que ses propres heures |
| **Statistiques** (`/statistiques`) | Par mois, trimestre, année ou période libre, comparés à la période précédente. Encaissements par mois et par nature (formules, frais d'inscription, drop-in / essai, boutique) et prévisions des mois à venir à partir des échéances des abonnements en cours (pauses, dates de fin et résiliations comprises ; les cartes ne se renouvellent pas d'elles-mêmes). MRR (somme des abonnements mensuels en cours) et revenu moyen par adhérent. Adhérents actifs, arrivées, départs (fin de formule sans reprise dans les 7 jours, archivage), taux d'attrition et rétention, départs à venir sous 30 jours. Remplissage et présence par type de cours, créneau, jour et coach, avec la grille des créneaux les plus pleins et les plus vides. Séances par semaine et par adhérent, adhérents sans venir depuis 14 jours avec un lien vers leur fiche. Export CSV de chaque tableau. Le tableau de bord affiche le MRR et les départs prévus |
| **Historique** | Journal de toutes les modifications : qui, quoi, quand, et l'avant/après de chaque champ. Filtres par type, personne et action |
| **Paramètres** | Nom, logo, description, adresse et contacts de la box. Couleurs principale et secondaire de la box, appliquées au back-office, à l'espace adhérent et à la page de connexion, avec aperçu en direct. Règles de réservation (délai d'annulation, ouverture des réservations, liste d'attente, pénalité en cas d'annulation tardive, moment où les adhérents découvrent le WOD). Pénalités d'absence. Publication du planning aux adhérents : X jours à l'avance, ou semaine par semaine à un jour et une heure donnés. Activation de chaque notification. Onglet « Facturation & relances » : mentions légales des factures, TVA, envoi des factures par e-mail, étapes de relance et suspension des réservations |

### Qui peut faire quoi

| | Gérant | Admin / accueil | Coach | Adhérent |
| --- | :-: | :-: | :-: | :-: |
| Demander une séance d'essai (formulaire public `/essai`, ouvert à tous, même sans compte) | ✓ | ✓ | ✓ | ✓ |
| Réserver / annuler ses cours, voir sa formule, acheter une formule ou un drop-in (espace adhérent) | | | | ✓ |
| Planning, cours, inscriptions, présences, feed, boutique (vente) | ✓ | ✓ | ✓ | |
| Programmation : écrire, voir les séances prêtes, tableau | ✓ | ✓ | ✓ (ses brouillons) | |
| Fiches adhérents (lecture) | ✓ | ✓ | ✓ | |
| Prospects (lecture) | ✓ | ✓ | ✓ | |
| Notes de suivi : écrire, lire celles de l'équipe, modifier les siennes | ✓ | ✓ | ✓ | |
| Lire et modifier toutes les notes, dont celles réservées aux gérants | ✓ | ✓ | | |
| Tâches : créer, cocher ; modifier celles qu'on a créées ou qui nous sont confiées | ✓ | ✓ | ✓ | |
| Modifier toutes les tâches | ✓ | ✓ | | |
| Marquer présent / absent, lever une pénalité d'absence | ✓ | ✓ | ✓ | |
| Ses propres heures | ✓ | ✓ | ✓ | |
| Créer ou annuler des cours, planning type, publier la semaine | ✓ | ✓ | | |
| Comptes, abonnements, IBAN, paiements, formules, codes promo, stock, e-mails, relances | ✓ | ✓ | | |
| Prospects : créer, suivre, réserver un essai, ouvrir le compte | ✓ | ✓ | | |
| Heures de toute l'équipe, historique, paramètres de la box | ✓ | ✓ | | |
| Statistiques (chiffre d'affaires, MRR, adhérents, remplissage) et leurs exports | ✓ | ✓ | | |
| Gérer l'équipe (dont nommer un gérant) | ✓ | ✓ (sauf gérants) | | |

### Tâches planifiées (`schedule:work`)

| Heure (UTC) | Tâche |
| --- | --- |
| 04:00 | Génère les cours à partir du planning type, au moins 4 semaines à l'avance et assez loin pour couvrir le planning publié |
| 05:00 | Clôture les abonnements arrivés à échéance, prévient les adhérents à J-7, termine les pauses |
| 05:15 | Crée les tâches de suivi : abonnés absents depuis 14 jours, formules qui se terminent dans 7 jours sans renouvellement (une fois chacune) |
| 05:30 | Crée les échéances mensuelles des abonnements hors paiement en ligne (SEPA, virement…) |
| 06:00 | Demande au prestataire de paiement de prélever les échéances SEPA dues des adhérents dont l'IBAN y est enregistré |
| 03:30 | Émet la facture des paiements payés ces 7 derniers jours qui n'en auraient pas (filet de sécurité) |
| 08:30 | Relance les paiements refusés selon les étapes réglées |
| 09:00 | Envoie les relances automatiques actives |
| Toutes les heures (h10) | Si la box demande de valider sa présence à chaque cours : marque absents, avec les pénalités de la box, les inscrits qui n'ont pas pointé à un cours terminé depuis moins de 24 h |

## Paiement en ligne

L'application ne dépend d'aucun prestataire : elle passe par l'interface `billing.Provider` (`billing/provider.go`), qui couvre les clients, la page de paiement, les mandats SEPA et leurs prélèvements, la vie d'un abonnement mensuel (résiliation à une date, pause, reprise) et la lecture des notifications. Les références du prestataire sont stockées avec son nom (`payment_provider`, `provider_subscription_ref`, `payments.provider` / `provider_ref`). Les paiements en ligne ont le moyen `online`, quel que soit le prestataire.

`PAYMENT_PROVIDER` choisit le prestataire : `stripe`, ou `none` pour le mode démo. Vide, Stripe est pris dès que `STRIPE_SECRET_KEY` est renseignée. Pour changer de prestataire, ou brancher une solution maison, il suffit d'écrire une autre implémentation de `billing.Provider` et de l'ajouter dans `services/services.go`. Ses notifications arrivent sur `/webhooks/{nom}`. Les abonnements déjà ouverts chez l'ancien prestataire gardent son nom : ils sont à migrer ou à laisser finir.

### Mode démo

Sans prestataire, le lien de paiement ouvre une page `/paiement-demo/{id}`, signée et valable 7 jours, qui simule un paiement réussi : l'abonnement passe en actif et le paiement est marqué payé. Un cours acheté en ligne a sa propre page, `/paiement-demo/paiements/{id}`, valable 24 heures, qui confirme le paiement et réserve le cours.

### Stripe

1. Dans `.env`, renseignez `STRIPE_SECRET_KEY` (`sk_test_…` puis `sk_live_…`) et `STRIPE_WEBHOOK_SECRET`. Ne commitez jamais ces valeurs.
2. Dans le tableau de bord Stripe, créez un webhook vers `https://votre-domaine/webhooks/stripe` avec ces événements :
   - `checkout.session.completed`
   - `invoice.paid`
   - `invoice.payment_failed`
   - `customer.subscription.deleted`
   - `payment_intent.succeeded`
   - `payment_intent.payment_failed`
3. Pour tester en local, lancez `stripe listen --forward-to localhost:8000/webhooks/stripe`.

Les formules récurrentes deviennent des abonnements Stripe, et les cartes et formules à durée deviennent des paiements uniques. Un code promo devient un coupon Stripe valable une fois, sur le premier paiement. Un drop-in ou un essai payant est un paiement unique par carte, rattaché au paiement de la box : le cours est réservé à la réception de `payment_intent.succeeded`. Un IBAN saisi à l'accueil est enregistré chez Stripe comme mandat SEPA, et ses échéances sont prélevées chaque matin : le paiement reste « Prélèvement en cours » jusqu'à la réponse de Stripe (quelques jours en SEPA). Un prélèvement refusé peut être relancé avec « Prélever à nouveau ». Un paiement refusé passe l'abonnement en « impayé » et envoie l'e-mail correspondant. Une résiliation laisse Stripe prélever jusqu'au dernier jour. Une pause suspend les prélèvements dès son premier jour, et la reprise les relance.

## Fonctionnalités activables (feature flags)

Chaque box a une base toujours active :

- planning, cours, planning type et types de cours ;
- réservations, invités (drop-in et essai réservés par l'équipe) ;
- adhérents, abonnements, formules, paiements ;
- e-mails et modèles, équipe, historique, paramètres, espace adhérent (planning, réservations, compte).

Tout le reste s'active box par box, une fonctionnalité à la fois :

| Nom | Fonctionnalité |
| --- | --- |
| `programming` | Programmation : séances du jour par type de cours, tableau, WOD montré aux adhérents |
| `performances` | Mouvements & perfs : catalogue de mouvements, records des adhérents, scores et classement des WOD |
| `checkin` | Pointage : les adhérents valident leur présence par QR code ou position, affiche de l'entrée |
| `gallery` | Galerie photos : photos des cours et des WOD, identifications |
| `feed` | Actus : fil d'actus de la box, envoyé par e-mail aux adhérents |
| `shop` | Boutique & stock : produits, ventes à l'accueil, stock |
| `online_sales` | Vente en ligne : achat de formules, drop-ins et essais depuis l'espace adhérent, codes promo |
| `prospects` | Prospects : suivi des prospects et formulaire d'essai public `/essai` |
| `invoices` | Factures : factures et avoirs numérotés, PDF, export comptable |
| `dunning` | Relances d'impayés : e-mails de relance et suspension des réservations après un paiement refusé |
| `no_shows` | Pénalités d'absence : séance décomptée, frais et suspension après des absences |
| `member_notes` | Notes adhérent : notes de l'équipe sur la fiche, rappels épinglés aux cours |
| `tasks` | Tâches : tâches de l'équipe et relances de suivi automatiques |
| `statistics` | Statistiques : tableaux de bord, exports CSV |
| `reminders` | Campagnes & relances : e-mails à un groupe d'adhérents, relances d'inactivité et anniversaires |
| `time_tracking` | Temps de travail : heures des coachs et export |
| `member_api` | API adhérent & Chalk+ : API REST `/api/v1` et interface Chalk+ `/plus/` |
| `login_codes` | Connexion par code : code reçu par e-mail ou SMS pour se connecter à l'API (avec l'API adhérent) |

Une fonctionnalité éteinte disparaît des menus et des pages, ses adresses répondent 404 (web et API), et ses tâches planifiées ne font rien.

- Une box existante au moment de la migration garde tout allumé.
- Une box créée ensuite démarre avec la base seule.
- Les données d'une fonctionnalité éteinte restent en base et reviennent quand on la rallume.

Le gérant et l'accueil les allument ou les éteignent dans **Paramètres → Fonctionnalités**. Chaque interrupteur s'applique tout de suite et s'inscrit dans l'historique. « Connexion par code » demande que l'API adhérent soit allumée.

Les valeurs sont dans la table `features` : une ligne par fonctionnalité et par box, avec la portée `Box|<id>`. On peut aussi les changer en ligne de commande :

```sh
go run . features                    # liste, avec l'état pour la box
go run . features:on feed shop       # allume
go run . features:off feed           # éteint
go run . features:on --all           # tout allumer (comme la démo)
go run . features:off --all          # revenir à la base
```

Le seeder `demo` allume tout. Dans les tests, `newBox` allume tout. `tests.New` seul démarre avec la base.

Pour ajouter une fonctionnalité :

1. Déclarez-la dans `features/features.go`, avec son libellé dans `Catalogue`.
2. Rangez ses routes dans un groupe `optional(route, features.X, …)` de `routes/web.go` ou `routes/api.go`.
3. Arrêtez ses effets de fond avec `features.On`.
4. Masquez son interface avec `useFeatures()` (`resources/js/lib/features.ts`). Les valeurs arrivent dans la prop partagée `features`.

## API adhérent et Chalk+

Les adhérents peuvent utiliser une interface externe, comme Chalk+, grâce à une API REST sous `/api/v1` (fonctionnalité `member_api`). Elle est décrite dans [API.md](API.md). Elle applique les mêmes règles que l'espace `/espace`.

Chalk+, l'espace adhérent branché sur cette API, est servi à `/plus/` (fichiers dans `public/plus/`). Il prend le nom, le logo et les couleurs de la box. Il reprend les vues du client Peppy+ à la racine du dépôt, qui reste branché sur Peppy. Pour héberger Chalk+ ailleurs, définissez `window.CHALK_API` avec l'adresse de l'API : `/api/*` accepte toutes les origines.

Chaque appareil reçoit son propre jeton. On l'obtient avec le mot de passe, ou avec un code à 6 chiffres reçu par e-mail ou par SMS. Le jeton se révoque à la déconnexion, et il ne fonctionne plus dès que le compte est archivé.

Les codes par SMS passent par Telnyx. Ils demandent ces variables dans `.env` :

```ini
SMS_SENDER=telnyx
SMS_FROM=+33…
TELNYX_KEY=…
```

Ne commitez jamais la clé. Avec `SMS_SENDER=log` (le réglage par défaut), le SMS est seulement écrit dans les logs. Pour lire le code en local, ajoutez `LOG_LEVEL=info,sms=debug`.

## Idées pour la suite

Fonctions souvent utiles dans une box, pas encore faites :

- **Application adhérent native** : l'espace web `/espace` existe ; il reste les notifications push et l'installation sur l'écran d'accueil (PWA).
- **Création de nouvelles box** (multi-box), prévue pour plus tard.
- **Check-in par badge** (NFC/RFID) à l'entrée, et borne dédiée sans compte coach connecté.
- **Documents** : suivi des certificats médicaux avec relance avant expiration (le champ existe déjà), décharge de responsabilité et règlement intérieur signés en ligne.
- **Promotions** : parrainage, codes promo sur les drop-ins et la boutique.
- **Performance** : tableau des records de la box, événements et compétitions internes.
- **Vidéos** sur les séances et les cours.
- **RGPD** : export et suppression des données d'un adhérent à sa demande.
- **Pilotage** : résumé quotidien par e-mail pour l'équipe, permissions plus fines par personne, sauvegardes automatiques de la base.
