# Améliorations de Peppy+

Ce que Peppy+ ajoute à l'application Peppy, et les problèmes rencontrés en route avec l'API.

## Interface

### Navigation

Menu du bas : **Planning, Perfs, Stats, Abonnement**. « Mes résas » s'ouvre depuis l'icône ticket de l'en-tête, avec une pastille indiquant le nombre de séances à venir. Le logo de la salle ouvre sa fiche et ses messages ; un point rouge signale un message non lu.

### Planning (accueil)

- **Prochaine séance en tête de page**, sur une seule ligne compacte : jour, heure, type de cours et délai (« dans 4 jours »). Un clic ouvre la fiche du cours, le bouton « Voir le WOD » affiche ce jour-là et descend jusqu'au WOD. Il n'apparaît que si le WOD de ce jour-là est publié (vérifié même quand la séance tombe une autre semaine que celle affichée).
- **Minuteur d'annulation** : le jour de la séance, une petite pastille affiche le temps restant pour annuler, seconde par seconde, puis « fermée ». L'heure limite vient des règles de la salle (2 h avant le cours chez Primal Athletic). Les jours précédents, un petit « ⏳ Annulation 4 j 17 h » reste visible sur la ligne du bouton, sans agrandir la carte. *En pause depuis décembre 2026 : Peppy ne donne plus les règles de la salle aux membres.*
- **Compteurs de la semaine affichée**, en une ligne discrète sous le titre de la semaine : séances réservées par rapport au quota de l'abonnement (« 1/3 séances ») et réservations en cours par rapport à la limite de la salle (« 2/4 résas en cours »).
- **Liste de cours compacte**, pour en voir le plus possible à l'écran : heure et durée, type de cours, jauge, puis le bouton (Réserver, Annuler…) en pleine largeur dessous sur mobile. Le coach, les inscrits, les invités, les délais et les quotas sont dans la fiche du cours.
- **Jauge de remplissage** : une case par place, de taille constante d'un cours à l'autre, qui change de couleur quand le cours se remplit, avec un libellé court (« 10 libres », « Complet », « 2 en att. »). La fiche du cours détaille le surbooking (« Complet · 1 en surnombre »).
- Interface volontairement sobre : pas de pastilles de couleur par type de cours, pas de filtre (la jauge suffit à repérer les places libres).
- **Erreurs en français** : les refus de l'API Peppy (en anglais) sont traduits. Quand une réservation est refusée et que le quota connu est atteint, le message le dit avec les chiffres (« Tu as déjà 4 réservations à venir, le maximum autorisé par ta salle (4)… »).
- **Journée déjà prise** : si tu as déjà une séance réservée ce jour-là, les autres cours sont atténués et sans bouton Réserver.
- **Boutons clairs** : Réserver, « + Liste d'attente » (action) distinct du statut « Attente #2 », et Annuler en rouge.
- **WOD du jour** affiché au-dessus des cours, en blocs repliables.
- Navigation au clavier (← →) entre les jours, glisser à gauche ou à droite sur les jours pour changer de semaine, rafraîchissement automatique des places toutes les 60 s.

### Suggestions de cours pour s'inscrire en un clic

- Bloc bien séparé du planning : encadré bleuté « Suggestions pour toi », avec l'explication, et chaque cours proposé sur sa propre carte.

- Peppy+ repère tes habitudes sur les 8 dernières semaines : même jour, même type de cours, à 1 h près, au moins 2 semaines sur 8.
- Il propose **2 cours à la fois** sur les 2 semaines à venir, avec un bouton Réserver ou « + Attente » direct.
- Les suggestions se renouvellent au fil de l'eau : dès que tu réserves ou que tu passes une suggestion (×), la suivante prend la place.
- Elles respectent le quota de l'abonnement : une semaine déjà pleine (3/3) n'est plus proposée, ni un jour où tu as déjà une séance. Les cours avec des places libres passent avant les cours complets.

### Fiche d'un cours

- **Minuteur détaillé** : temps restant pour annuler et heure limite.
- **Inscrits avec leur photo**, présence confirmée (✓), liste d'attente dans l'ordre, et ta propre place mise en avant.
- **Invités** : les drop-in et séances d'essai, comptés par la salle mais invisibles pour les membres, apparaissent en « +1 invité · drop-in / essai ».
- **Photo agrandie au survol** d'un avatar, avec le nom complet.
- Bouton « Je suis là » pour confirmer sa présence sur place (géolocalisation), dans la fenêtre prévue par la salle.

### Ta salle

- **Fiche de la salle** au clic sur son logo, en haut à gauche. En tête, les **messages de la salle** (fermetures, cours annulés…) : les deux plus récents et les non lus ouverts, les autres repliés. Un point rouge sur le logo signale un message non lu. Ensuite : photos, adresse et boutons Itinéraire, Appeler et E-mail, horaires de la semaine (jour en cours mis en avant, « Ouvert » ou « Fermé » en ce moment), coachs avec leur photo, présentation de la salle et prix de la séance à l'unité.

### Perfs

- **Records des mouvements que tu pratiques uniquement** : meilleure charge (1RM, ou 1RM estimé avec la formule d'Epley), meilleures charges par nombre de répétitions (3RM, 5RM…), petite courbe de progression et gain depuis la première perf (« +37 kg depuis juil. 2024 »).
- **Scores sur les WOD** (Helen, Grace…) : dernier score, niveau, record, ressenti (😁 à 💀) et dernier commentaire. La fiche d'un WOD affiche sa description pour chaque niveau (RX, Inter, Débutant), au niveau de ton dernier score par défaut, les conseils, et chaque score avec son commentaire, modifiable.
- **Fiche d'un mouvement** : historique complet et **calcul des charges** à partir du 1RM (modifiable). Les préréglages vont de 50 à 95 %, on peut saisir un pourcentage libre, et ★ ajoute un pourcentage aux favoris, affichés en premier.
- **Ajout d'une perf** sans liste déroulante : un champ de recherche (sans correction automatique) parmi les 95 mouvements et les WOD (les tiens, puis ceux de l'API). On y saisit la charge et les répétitions, le temps (min:s) ou les reps, le niveau, le ressenti et un commentaire pour un WOD, et la date. Entrée choisit le premier résultat.

### Mes réservations

- Séances à venir avec le délai (« dans 4 jours ») et le bouton Annuler.
- Historique des 90 derniers jours, groupé par mois, avec la date complète (jour, mois, année).

### Statistiques

Calculées sur **toutes les séances, tous abonnements confondus** :

- Total, séances de l'année et comparaison avec l'an dernier à la même date.
- Semaines actives, série en cours, meilleure série, moyenne par semaine, semaines au quota.
- **Bilan** : heures d'entraînement, meilleur mois, meilleure semaine, **coût moyen par séance** (total payé en abonnements et cartes ÷ séances).
- Carte des semaines actives (façon GitHub), séances par mois, par jour, par heure, par type de cours.
- **Anecdotes** :
  - jour de démotivation (jour de cours le plus souvent annulé, en proportion) ;
  - jour de motivation (jour où tu réserves le plus pour la suite, et à quelle heure) ;
  - annulations « ping-pong » (réservé puis annulé dans la demi-heure) ;
  - annulation la plus tardive ;
  - résas nocturnes ;
  - plus longue pause entre deux séances.
- Habitudes : créneau favori, **délai moyen de réservation** et part réservée le jour même, annulations (dont tardives), listes d'attente ratées, présences confirmées.

### Abonnement

- Abonnement en cours : séances de la semaine, quotas, séances faites avec cet abonnement.
- **Renouvellement et paiement** : date de renouvellement automatique (ou de fin, sans renouvellement), moyen de paiement et jour de prélèvement, paiement d'avance. (La durée du réengagement et la suspension en cours ne sont plus fournies par Peppy depuis décembre 2026.) Une alerte rouge signale les paiements impayés, avec le montant.
- **Documents** : contrat adhérent (PDF) et historique des paiements de chaque abonnement, avec le total payé.
- **Règles de la salle** en clair : quotas, délai d'annulation, fin des inscriptions, ouverture du planning, confirmation sur place, liste d'attente. *En pause depuis décembre 2026 : Peppy ne donne plus ces règles aux membres.*
- **Anciens abonnements** (expirés) dans un bloc repliable.
- **Autres achats** (caisse) repliables, avec le total et le nom des produits.

## Technique

- **Aucune dépendance** : un serveur Node de 80 lignes et du JavaScript natif.
- **Cache des images** : le CDN Peppy n'envoie aucun `Cache-Control`. Le serveur local garde photos et logos sur disque et les renvoie avec un cache d'un an (`immutable`). Après le premier affichage, plus rien n'est retéléchargé.
- **Session longue** : le jeton d'accès dure 1 h. Le serveur relaie le cookie de renouvellement de Peppy, ce qui permet de le renouveler sans redemander le mot de passe.
- **Économie de requêtes** : les inscrits des séances passées sont gardés en mémoire pendant la session (ils ne changent plus). Les records des 95 mouvements arrivent en **une seule requête** grâce aux alias GraphQL (`e0: getMyPerformances(…) e1: …`). Les mouvements déjà pratiqués sont chargés en premier, et les autres ne sont revérifiés qu'une fois par jour.
- Aucune donnée personnelle stockée côté serveur (voir le [README](README.md#données-personnelles)).

## Problèmes rencontrés avec l'API Peppy

| Problème | Conséquence | Solution |
| --- | --- | --- |
| Le champ `createdAt` d'une réservation fait échouer `getSlots` en entier. | La liste des inscrits était toujours vide (« Liste non visible »). | Champ retiré de la requête. |
| `getSlots` ne renvoie plus un cours une fois qu'il a commencé. | Plus d'inscrits sur le cours en cours ou passé. | Passage par `getSlot(id)`, qui fonctionne pour tous les cours (puis par `getRestrictedSlot`, voir plus bas). |
| Deux adresses de CDN coexistent (`peppy-prod-cdn.s3.eu-west-3.amazonaws.com` et `peppy-prod-cdn.s3.amazonaws.com`). | Certaines photos refusées par le cache (erreur 400). | Les deux formes sont acceptées, avec repli sur les initiales si une photo ne charge pas. |
| Le CDN n'envoie ni `Cache-Control` ni bon type de fichier (`application/octet-stream`). | Photos revérifiées à chaque affichage. | Cache disque et détection du format (JPEG, PNG, WebP…) dans le serveur local. |
| Les drop-in ne sont pas lisibles par les membres (`Slot.dropin` fait échouer la requête). | Le compteur dit 14/14 mais seuls 13 noms sont visibles. | Écart affiché comme « +1 invité · drop-in / essai ». |
| L'API n'autorise que ses propres domaines et `localhost` (CORS). | Impossible d'héberger l'interface seule sur GitHub Pages. | Le relais `server.mjs` reste nécessaire. |
| Le logo de la salle est blanc sur fond transparent. | Invisible sur le fond blanc prévu. | Fond sombre derrière le logo. |
| Un abonnement « expiré » de 3 minutes, sans séance (erreur de saisie de la salle). | Bruit dans la liste des abonnements. | Les abonnements expirés de moins d'un jour sans séance sont masqués. |
| Les coachs ne sont pas renseignés sur les cours de cette salle. | Pas de stat « coach préféré ». | Non exploité. |
| Les records ne se lisent qu'exercice par exercice (`getMyPerformances` exige un `exerciseId`, sur 95 exercices) et `getMyPRsOnExercise` renvoie une liste vide. | Pas de vue « tous mes records ». Interroger les mouvements un par un fait 95 requêtes, et 10 requêtes simultanées font renvoyer une page HTML d'erreur par l'API. | Une seule requête avec un alias GraphQL par mouvement (environ 2,5 s), mémorisation de ceux qui ont des records, calcul des records côté client. |
| `getBox` (règles de la salle) est réservé aux gérants depuis novembre 2026 et répond `unauthorized`, comme un jeton expiré. | L'app déconnectait juste après la connexion. | Déconnexion seulement si `me` est refusé ; règles lues via `getSlot { box { parameters } }` (vides dans la liste `getSlots`), jusqu'à ce que Peppy ferme aussi cette requête en décembre 2026. |
| `getSlot` répond `unauthorized` aux membres depuis décembre 2026, même pour `getSlot { id }`. | Liste des inscrits vide (« Liste non visible ») alors que l'appli Peppy l'affiche. | Passage par `getRestrictedSlot(id)`, nouvelle requête de Peppy, qui marche aussi pour les cours passés. Son champ `numberOfReservation` fait échouer la requête (erreur du serveur) : il n'est pas demandé. |
| Depuis décembre 2026, la salle n'est plus renvoyée aux membres que sous sa forme réduite (`RestrictedBox`), dont les paramètres se limitent à `areSlotReservationsVisibleToMembers`. Toutes les requêtes qui renvoient la salle complète (`getSlot`, `getBox`, `getBoxes`, `getSlotTypes`, `getWorkouts`, `getOffers`, `getUserReservations`…) répondent `unauthorized`. | Plus de règles de la salle : délai d'annulation, limite de réservations, fermeture des inscriptions. | Lecture supprimée ; l'app garde ses valeurs par défaut. |
| Les abonnements renvoyés aux membres (`RestrictedEnrollment`) n'ont plus `lastUse`, `renewalType` ni `suspension` (décembre 2026). | La requête des abonnements échouait en entier (erreur 400) : onglet Abonnement vide. | Champs retirés ; plus de suspension ni de durée de réengagement affichées. |
| Aucune mutation pour marquer un message de la salle comme lu. | Pas de « lu » partagé avec l'appli Peppy. | Non lu = `hasBeenSeen` faux et plus récent que le dernier message ouvert dans Peppy+ (mémorisé dans le navigateur). |
| Aucun des 95 mouvements n'a de vidéo ni de description (`Exercise.videoLink`, `description`). | Pas de vidéo de démonstration. | Non exploité. |
| Certaines photos de coach renvoient 403 sur le CDN Peppy. | Image manquante. | Initiales affichées à la place. |
| Les erreurs de l'API exposent ses détails internes (requêtes Prisma, chemins de fichiers du serveur). | Messages d'erreur illisibles pour l'utilisateur. | Non traité : à signaler à Peppy. |
| Les performances n'ont pas de champ « date » : seule `createdAt` existe, alors que l'enregistrement accepte une date. | Date des perfs à lire dans `createdAt`. | `createdAt` utilisée comme date de la perf. |
| `getMyRankingStats` renvoie des compteurs à zéro alors que des scores existent (`getRankings` avec `user`). | Stats de WOD trompeuses. | Utiliser `getRankings` directement. |
