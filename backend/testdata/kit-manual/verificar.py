"""Verifica el encadenado y la firma de las filas de un proceso publicado, con la misma lógica que
pagina-publica/verificar.sh pero sin jq (escenario 22 del quickstart).

Uso: python 22-verificar.py 2026-II.json clave-publica.pem
"""
import base64, hashlib, json, os, shutil, subprocess, sys, tempfile

sys.stdout.reconfigure(encoding="utf-8")

# OpenSSL: el del PATH o el que instala Git para Windows.
CANDIDATOS = (r"C:\Program Files\Git\usr\bin\openssl.exe", r"C:\Program Files\Git\mingw64\bin\openssl.exe")
OPENSSL = shutil.which("openssl") or next((c for c in CANDIDATOS if os.path.exists(c)), None)
if not OPENSSL:
    sys.exit("No se encontró openssl: instale Git para Windows o agregue openssl al PATH.")

archivo, clave = sys.argv[1], sys.argv[2]
filas = json.load(open(archivo, encoding="utf-8"))
anterior = None
with tempfile.TemporaryDirectory() as tmp:
    for f in filas:
        n = f["secuencia"]
        # 1. JSON canónico: claves ordenadas, sin espacios, UTF-8, sin hash ni firma.
        canon = json.dumps({k: v for k, v in f.items() if k not in ("hash", "firma")},
                           sort_keys=True, separators=(",", ":"), ensure_ascii=False).encode()
        # 2. Encadenado.
        if hashlib.sha256(canon).hexdigest() != f["hash"]:
            sys.exit(f"Fila {n}: el hash no coincide con su contenido")
        if f.get("hash_anterior") != anterior:
            sys.exit(f"Fila {n}: hash_anterior no coincide con la fila previa")
        # 3. Firma Ed25519.
        datos, firma = os.path.join(tmp, "fila.json"), os.path.join(tmp, "fila.sig")
        open(datos, "wb").write(canon)
        open(firma, "wb").write(base64.b64decode(f["firma"]))
        r = subprocess.run([OPENSSL, "pkeyutl", "-verify", "-pubin", "-inkey", clave, "-rawin",
                            "-in", datos, "-sigfile", firma], capture_output=True, text=True)
        if r.returncode != 0:
            sys.exit(f"Fila {n}: la firma no verifica ({r.stderr.strip()})")
        print(f"Fila {n} ({f['tipo']}): {r.stdout.strip()}")
        anterior = f["hash"]
print(f"Las {len(filas)} filas de {archivo} están encadenadas y firmadas correctamente.")
