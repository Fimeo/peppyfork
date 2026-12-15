# Postgres with the app's own role. POSTGRES_USER is a superuser, and row level security does not
# apply to a superuser: the app connects as APP_DB_USER instead, which owns the database but is
# neither superuser nor BYPASSRLS, so each box only ever sees its own rows.
FROM postgres:17-alpine
COPY 10-app-role.sh /docker-entrypoint-initdb.d/
