#!/bin/sh
# Runs once, when the data volume is created.
set -eu
: "${APP_DB_USER:?APP_DB_USER is required}"
: "${APP_DB_PASSWORD:?APP_DB_PASSWORD is required}"

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
    -v app_user="$APP_DB_USER" -v app_password="$APP_DB_PASSWORD" -v db="$POSTGRES_DB" <<'SQL'
create role :"app_user" login nosuperuser nobypassrls nocreaterole nocreatedb password :'app_password';
alter database :"db" owner to :"app_user";
alter schema public owner to :"app_user";
SQL
