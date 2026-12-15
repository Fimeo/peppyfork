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

1. **DNS** : un enregistrement `A` pour `APP_DOMAIN` et un *wildcard* `*.APP_DOMAIN` vers le serveur.
2. **Certificat** : les sous-domaines demandent un certificat *wildcard*, que Let's Encrypt n'émet qu'avec un challenge DNS. Dans Dokploy, ajouter à Traefik un résolveur DNS (chez OVH : `dnsChallenge.provider=ovh` et les clés API OVH), puis mettre son nom dans `TRAEFIK_CERT_RESOLVER`.
3. **Projet** : un service *Compose* qui pointe sur ce dépôt, chemin `gestion/docker-compose.dokploy.yml`. Ne pas ajouter de domaine dans l'onglet Domains : les labels Traefik du compose s'en chargent.
4. **Variables** : copier `deploy/dokploy.env.example` dans l'onglet Environment et le remplir.
5. **Déployer**, puis ouvrir la première box depuis le terminal du conteneur `app` :
   `./app box:create --slug ma-box --email gerant@exemple.fr --prenom Alex --nom Martin "CrossFit Exemple"`
   (la migration crée déjà une box `ma-box` vide : `./app boxes` les liste).
6. **Stripe** : un webhook vers `https://APP_DOMAIN/webhooks/stripe`, qui écoute les événements des comptes connectés (`STRIPE_CONNECT=true`) ; son secret va dans `STRIPE_WEBHOOK_SECRET`.

## À savoir

- Le rôle de l'application n'est pas superutilisateur : c'est ce qui fait respecter la séparation entre box par Postgres. Ne pas mettre `POSTGRES_USER` dans `DATABASE_URL`.
- Le script du rôle ne tourne qu'à la création du volume `pgdata`. Sur une base existante, créer le rôle à la main (voir `deploy/postgres/10-app-role.sh`).
- Les photos et logos sont dans le volume `storage` : à inclure dans les sauvegardes, avec `pgdata`.
- Les conteneurs de l'app tournent en lecture seule, sans privilèges, sous l'utilisateur `app`.
