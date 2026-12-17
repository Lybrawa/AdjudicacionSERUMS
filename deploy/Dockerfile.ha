FROM postgres:17
RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends patroni python3-etcd python3-psycopg2 etcd-server haproxy pgbackrest ca-certificates && rm -rf /var/lib/apt/lists/*
USER postgres
ENTRYPOINT []
