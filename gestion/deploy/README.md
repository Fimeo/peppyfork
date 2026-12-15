# Déploiement sur Dokploy

`docker-compose.dokploy.yml` (à la racine de `gestion/`) lance :

| Service | Rôle |
| --- | --- |
| `postgres` | Postgres 17, avec le rôle `APP_DB_USER` créé au premier démarrage (`deploy/postgres`) |
| `redis` | Sessions, cache, files d'attente |
| `migrate` | Lance les migrations à chaque déploiement, puis s'arrête ; les autres attendent qu'il réussisse |
| `app` | Le site et l'API, derrière Traefik |
| `worker` | Les jobs en file (e-mails, SMS, webhooks…) |
| `scheduler` | Les tâches planifiées (relances, prélèvements, factures…) |

## Mise en place

1. **DNS** : un enregistrement `A` (ou `CNAME`) pour `APP_DOMAIN` vers le serveur Dokploy, et un par box servie sur son sous-domaine.
2. **Projet** : un service *Compose*, fournisseur GitHub, dépôt `fimeo/peppyfork`, branche `v2`, chemin `./gestion/docker-compose.dokploy.yml`. Laisser l'onglet *Domains* vide : les labels Traefik du compose s'en chargent, avec un certificat Let's Encrypt par hôte.
3. **Variables** : copier `deploy/dokploy.env.example` dans l'onglet *Environment* et le remplir. Les secrets se génèrent avec `openssl rand -hex 24`, la clé avec `echo "base64:$(openssl rand -base64 32)"`.
4. **Déployer**. Le service `migrate` crée les tables et une box vide, `ma-box`, servie sur `APP_DOMAIN` si `TENANCY_DEFAULT_BOX=ma-box`.
5. **Données de test** (facultatif) : depuis le terminal du conteneur `app` (*Docker* › `app` › *Terminal*), `./app db:seed --force`. La box devient « CrossFit Les Docks », avec son équipe, une centaine d'adhérents, le planning et les paiements. Le gérant a l'e-mail `SEED_OWNER_EMAIL`, et tous les comptes de démo (`accueil@demo.fr`, `coach@demo.fr`, `adherent@demo.fr`…) le mot de passe `SEED_PASSWORD`. À ne lancer qu'une fois, sur une base neuve.
6. **Box réelle** : `./app box:create --slug ma-box-reelle --email gerant@exemple.fr --prenom Alex --nom Martin "CrossFit Exemple"` crée la box et son gérant, qui reçoit son mot de passe par e-mail (il faut donc l'envoi d'e-mails). Ajouter son hôte à `TRAEFIK_HOSTS` et au DNS.
7. **Stripe** : un webhook vers `https://APP_DOMAIN/webhooks/stripe`, qui écoute les événements des comptes connectés (`STRIPE_CONNECT=true`) ; son secret va dans `STRIPE_WEBHOOK_SECRET`.

Pour servir toutes les box sans toucher au DNS ni à Traefik à chaque fois, il faut un enregistrement *wildcard* `*.APP_DOMAIN`, un certificat *wildcard* (résolveur Traefik à challenge DNS, chez OVH avec ses clés API, déclaré sur le routeur `chalk-websecure` par les labels `tls.domains[0].main` et `tls.domains[0].sans`), et :

```ini
TRAEFIK_HOSTS=Host(`chalk.exemple.fr`) || HostRegexp(`^[a-z0-9-]+\.chalk\.exemple\.fr$`)
```

## À savoir

- Le rôle de l'application n'est pas superutilisateur : c'est ce qui fait respecter la séparation entre box par Postgres. Ne pas mettre `POSTGRES_USER` dans `DATABASE_URL`.
- Le script du rôle ne tourne qu'à la création du volume `pgdata`. Sur une base existante, créer le rôle à la main (voir `deploy/postgres/10-app-role.sh`).
- Les photos et logos sont dans le volume `storage` : à inclure dans les sauvegardes, avec `pgdata`.
- Les conteneurs de l'app tournent en lecture seule, sans privilèges, sous l'utilisateur `app`.
