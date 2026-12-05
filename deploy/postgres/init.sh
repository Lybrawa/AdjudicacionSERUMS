#!/bin/sh
# Crea el rol con el que se conecta la API. El esquema pertenece a serums_owner;
# la API no puede modificar ni borrar la auditoría (R-10).
set -e
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE serums_api LOGIN PASSWORD '${SERUMS_API_PASSWORD}';
GRANT CONNECT ON DATABASE serums TO serums_api;
GRANT USAGE ON SCHEMA public TO serums_api;
ALTER DEFAULT PRIVILEGES FOR ROLE serums_owner IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO serums_api;
ALTER DEFAULT PRIVILEGES FOR ROLE serums_owner IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO serums_api;
SQL
