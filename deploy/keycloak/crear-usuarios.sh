#!/bin/sh
# Alternativa si Keycloak no reemplaza los marcadores ${...} al importar el reino:
# fija las contraseñas y el secreto del cliente con kcadm.sh leyendo las variables de entorno.
# Uso (dentro del contenedor): sh /opt/keycloak/data/import/crear-usuarios.sh
set -e
: "${KC_DEV_PASSWORD:?falta KC_DEV_PASSWORD}"
: "${KC_BFF_CLIENT_SECRET:?falta KC_BFF_CLIENT_SECRET}"
KC=/opt/keycloak/bin/kcadm.sh
$KC config credentials --server http://localhost:8080 --realm master --user admin --password "$KC_DEV_PASSWORD"
for u in admin1 admin2 aprobador1 aprobador2 inst-diresa-aya inst-essalud auditor1; do
  $KC set-password -r serums-dev --username "$u" --new-password "$KC_DEV_PASSWORD"
done
ID=$($KC get clients -r serums-dev -q clientId=serums-bff --fields id --format csv --noquotes)
$KC update "clients/$ID" -r serums-dev -s "secret=$KC_BFF_CLIENT_SECRET"
