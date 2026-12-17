"""Ensayo aislado de la 003. Requiere Docker y la imagen de Dockerfile.ha."""
import os, secrets, subprocess, time, json, hashlib

tag = 'qa003-' + secrets.token_hex(4)
image = 'serums003:qa-ha'
created = []
nodes = ['n1', 'n2', 'n3']
password = secrets.token_hex(24)
cipher = secrets.token_hex(32)


def docker(*args, data=None, check=True):
    p = subprocess.run(['docker', *args], input=data, capture_output=True, timeout=150)
    if check and p.returncode:
        raise RuntimeError(p.stderr.decode(errors='replace')[-700:])
    return p.stdout


def run(name, *cmd, data=None):
    docker('run', '-di', '--network', tag, '--network-alias', name,
           '--name', tag + name, image, *cmd)
    created.append(tag + name)
    if data:
        execute(name, 'sh', '-c', 'umask 077; cat >/tmp/qa && touch /tmp/listo', data=data.encode())


def execute(name, *cmd, **kwargs):
    return docker('exec', *(['-i'] if 'data' in kwargs else []), tag + name, *cmd, **kwargs)


def wait(fn, seconds=90):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        result = fn()
        if result:
            return result
        time.sleep(.4)
    raise TimeoutError(fn.__name__)


def sql(q, via='proxy', check=True):
    port = '5432'
    return execute('proxy', 'env', 'PGCONNECT_TIMEOUT=3','PGOPTIONS=-c statement_timeout=12000', 'psql', '-w', '-XAtq', '-v', 'ON_ERROR_STOP=1', '-h', via,
                   '-p', port, '-U', 'postgres', '-c', q, check=check).decode().strip()


def leader():
    addr = sql("select host(inet_server_addr())", check=False)
    if addr:
        for n in nodes:
            ip = docker('inspect','-f','{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}',tag+n).decode().strip()
            if ip == addr:
                return n


def pgconfig(n):
    return f"""scope: serums003
name: {n}
restapi:
  listen: 0.0.0.0:8008
  connect_address: {n}:8008
etcd3:
  hosts: e1:2379,e2:2379,e3:2379
bootstrap:
  dcs:
    ttl: 12
    loop_wait: 2
    retry_timeout: 4
    synchronous_mode: true
    synchronous_mode_strict: true
    postgresql:
      parameters:
        archive_mode: 'on'
        archive_command: 'pgbackrest --config=/tmp/back.conf --stanza=demo archive-push %p'
  initdb:
    - data-checksums
    - encoding: UTF8
  pg_hba:
    - local all all trust
    - host all all 0.0.0.0/0 scram-sha-256
    - host replication repl 0.0.0.0/0 scram-sha-256
postgresql:
  listen: 0.0.0.0:5432
  connect_address: {n}:5432
  data_dir: /tmp/pg
  bin_dir: /usr/lib/postgresql/17/bin
  authentication:
    superuser:
      username: postgres
      password: {password}
    replication:
      username: repl
      password: {password}
  parameters:
    cluster_name: {n}
    unix_socket_directories: /tmp
"""


def backconf():
    return f"""[global]
repo1-path=/tmp/repo
repo1-retention-full=1
repo1-cipher-type=aes-256-cbc
repo1-cipher-pass={cipher}
log-level-file=off
[demo]
pg1-path=/tmp/pg
pg1-socket-path=/tmp
"""


def start():
    peers = ','.join(f'e{i}=http://e{i}:2380' for i in '123')
    for i in '123':
        n = 'e'+i
        run(n, 'etcd', '--name', n, '--data-dir', '/tmp/data',
            '--initial-cluster', peers, '--listen-client-urls', 'http://0.0.0.0:2379',
            '--advertise-client-urls', f'http://{n}:2379',
            '--listen-peer-urls', 'http://0.0.0.0:2380',
            '--initial-advertise-peer-urls', f'http://{n}:2380')
    for n in nodes:
        run(n, 'sh', '-ec', 'while [ ! -f /tmp/listo ]; do sleep .2; done; exec patroni /tmp/qa')
        execute(n, 'sh', '-ec', 'umask 077; cat >/tmp/back.conf', data=backconf().encode())
        execute(n, 'sh', '-ec', 'umask 077; cat >/tmp/qa; touch /tmp/listo', data=pgconfig(n).encode())
    haproxy = """defaults
  mode tcp
  timeout connect 1s
  timeout client 30s
  timeout server 30s
listen pg
  bind *:5432
  option httpchk GET /primary
  default-server inter 500ms fall 2 rise 1 on-marked-down shutdown-sessions
""" + ''.join(f'  server {n} {n}:5432 check port 8008\n' for n in nodes)
    run('proxy', 'sh', '-ec', 'while [ ! -f /tmp/listo ]; do sleep .2; done; exec haproxy -W -db -f /tmp/qa', data=haproxy)
    execute('proxy','sh','-ec','umask 077; cat >~/.pgpass',data=f'*:*:*:*:{password}\n'.encode())


def backup(n):
    def pgbr(action):
        execute(n,'pgbackrest','--config=/tmp/back.conf','--stanza=demo',action)
    pgbr('stanza-create')
    pgbr('backup')
    return execute(n,'tar','-C','/tmp','-cf','-','repo')


def ensayo():
    start()
    time.sleep(10)
    n = wait(leader)
    print('Lider', n, flush=True)
    assert n in nodes
    wait(lambda: sql("select count(*) from pg_stat_replication where state='streaming'") == '2')
    sql("create table cargos(id integer primary key, huella text); insert into cargos select i,md5(i::text) from generate_series(1,4000)i")
    fingerprint = "select md5(string_agg(huella,',' order by id)) from cargos where id<=4000"
    before = sql(fingerprint)
    assert before and sql("select count(*) from pg_stat_replication where sync_state='sync'")=='1'
    print('4000 confirmados',before,flush=True)
    snapshot=time.monotonic()
    data = backup(n)
    print('Backup',len(data),flush=True)
    t=time.monotonic()
    docker('kill',tag+n,tag+'e'+n[1])
    def ready():
        who=leader()
        if who in nodes and who!=n:
            return sql("insert into cargos values(4001,'recuperado') on conflict(id) do update set huella=excluded.huella returning id",check=False)=='4001'
    wait(ready)
    elapsed=time.monotonic()-t
    assert sql(fingerprint)==before
    assert sql("select count(*) from pg_stat_replication where sync_state='sync'")=='1'
    print('Intervalo entre instantanea y escritura 4001', round(time.monotonic()-snapshot,2),'s',flush=True)
    print('Promocion',leader(),round(elapsed,2),'s. Sin perdidas. Replica sincrona.',flush=True)
    restore(data,before,fingerprint)

def restore(data,before,fingerprint):
    import tempfile, pathlib
    t=time.monotonic()
    if os.getenv('QA_R2')=='1':
        def param(k):
            return os.environ['INSCRIPCION_R2_'+k]
        endpoint=param('ENDPOINT')
        import re
        if not re.fullmatch(r'https://[a-f0-9]{32}\.r2\.cloudflarestorage\.com',endpoint) or not re.fullmatch('[a-z0-9-]+',param('BUCKET')):
            raise ValueError('endpoint R2')
        url=endpoint+'/'+param('BUCKET')+'/qa003/'+tag+'.tar'
        auth=('user = "'+param('ACCESS_KEY_ID')+':'+param('SECRET_ACCESS_KEY')+'"\n').encode()
        def request(*opts):
            return subprocess.run(['curl','-q','--config','-','--fail','--silent','--show-error',
                '--aws-sigv4','aws:amz:auto:s3',*opts,url],input=auth,stdout=subprocess.PIPE,check=True).stdout
        with tempfile.TemporaryDirectory() as d:
            f=pathlib.Path(d)/'respaldo.tar'
            f.write_bytes(data)
            request('-T',str(f))
        print('R2 copia cifrada',tag,flush=True)
        t=time.monotonic()
        recovered=request()
        assert hashlib.sha256(data).digest()==hashlib.sha256(recovered).digest()
        data=recovered
    run('restore','sleep','infinity')
    execute('restore','sh','-ec','umask 077; cat >/tmp/back.conf',data=backconf().encode())
    execute('restore','tar','-C','/tmp','-xf','-',data=data)
    execute('restore','pgbackrest','--config=/tmp/back.conf','--stanza=demo','--type=immediate','--target-action=promote','restore')
    execute('restore','pg_ctl','-D','/tmp/pg','-o',"-c listen_addresses='' -c archive_mode=off -k /tmp",'-l','/tmp/pg.log','-w','start')
    assert execute('restore','psql','-h','/tmp','-Atc',fingerprint).decode().strip()==before
    count=execute('restore','psql','-h','/tmp','-Atc','select count(*) from cargos').decode().strip()
    if count!='4000':
        raise RuntimeError('recuento inesperado')
    print('Restauracion',round(time.monotonic()-t,2),'s. 4000/4000 registros del respaldo.',flush=True)
    if os.getenv('QA_R2')=='1':
        request('-X','DELETE')
        print('Copia efimera eliminada')


if __name__=='__main__':
    docker('network','create','--internal',tag)
    try:
        ensayo()
    except Exception:
        for name in created:
            result=subprocess.run(['docker','logs','--tail','4',name],capture_output=True)
            print(name,(result.stdout+result.stderr).decode(errors='replace')[-500:].replace(password,'***').replace(cipher,'***'))
        raise
    finally:
        if created:
            docker('rm','-fv',*created,check=False)
        docker('network','rm',tag,check=False)
