"""Arma la carpeta pruebas-manuales/ con los archivos de cada escenario del quickstart (T168).

Uso, desde la raíz del repositorio (requiere Go y Python 3.10 o más reciente):

    python backend/testdata/kit-manual/armar.py

Genera los datos sintéticos con cmd/gen-datos (semilla 2026) y deja todo en pruebas-manuales/, que Git
ignora. La guía de uso está en specs/001-proceso-oferta-padron/guia-pruebas-manuales.md.
"""
import csv, io, json, shutil, subprocess, sys
from pathlib import Path

raiz = Path(__file__).resolve().parents[3]
verificador = Path(__file__).with_name("verificar.py")


def gen_datos(salida: str, *args: str) -> None:
    subprocess.run(["go", "-C", str(raiz / "backend"), "run", "./cmd/gen-datos", "-salida", salida, *args],
                   check=True, capture_output=True)


gen_datos("testdata/generados")
gen = raiz / "backend/testdata/generados"
kit = raiz / "pruebas-manuales"
kit.mkdir(exist_ok=True)
for hijo in kit.iterdir():
    shutil.rmtree(hijo) if hijo.is_dir() else hijo.unlink()
(kit / "sc-009").mkdir()

esperado = json.loads((gen / "esperado.json").read_text(encoding="utf-8"))
a = esperado["archivos"]

def copiar(origen: Path, destino: str):
    shutil.copyfile(origen, kit / destino)

copiar(gen / "esperado.json", "esperado.json")
copiar(gen / a["oferta_errores"], "04-oferta_errores.csv")
copiar(gen / a["oferta_valida"], "05-07-oferta_valida.xlsx")
copiar(gen / a["padron_errores"], "09-padron_errores.xlsx")
copiar(gen / a["padron_valido"], "10-11-15-padron_valido.csv")
copiar(gen / a["padron_3_diferencias"], "13-padron_3_diferencias.csv")
copiar(gen / a["padron_otro_orden"], "15-padron_otro_orden.csv")

# Errores esperados en tabla, para compararlos con el reporte de la web (escenarios 4 y 9).
for clave, nombre in (("errores_oferta", "04-errores_esperados.csv"), ("errores_padron", "09-errores_esperados.csv")):
    with open(kit / nombre, "w", newline="", encoding="utf-8-sig") as f:
        w = csv.writer(f)
        w.writerow(["fila", "columna", "codigo_motivo"])
        for e in sorted(esperado[clave], key=lambda e: (e["fila"], e["columna"])):
            w.writerow([e["fila"], e["columna"], e["codigo"]])

# Escenarios 28 y 29: padrón corregido a partir del padrón aprobado.
texto = (gen / a["padron_valido"]).read_text(encoding="utf-8", newline="")
filas = list(csv.reader(io.StringIO(texto)))
cab, datos = filas[0], filas[1:]
i_doc, i_tipo, i_prof, i_nota = cab.index("numero_documento"), cab.index("tipo_documento"), cab.index("profesion"), cab.index("nota")
dni = [i for i, f in enumerate(datos) if f[i_tipo] == "DNI"]
autorizada, otra = dni[0], dni[1]

def con_notas(cambios):
    nuevas = [list(f) for f in datos]
    for i, nota in cambios.items():
        nuevas[i][i_nota] = nota
    out = io.StringIO()
    w = csv.writer(out, lineterminator="\n")
    w.writerow(cab)
    w.writerows(nuevas)
    return out.getvalue()

def otra_nota(actual: str) -> str:
    return "12.0000" if actual != "12.0000" else "13.0000"

n_aut, n_otra = otra_nota(datos[autorizada][i_nota]), otra_nota(datos[otra][i_nota])
(kit / "28-padron_correccion_fuera_de_alcance.csv").write_text(con_notas({autorizada: n_aut, otra: n_otra}), encoding="utf-8", newline="")
(kit / "29-padron_correccion_valida.csv").write_text(con_notas({autorizada: n_aut}), encoding="utf-8", newline="")

# Escenarios 36 y 37: archivos por institución para el proceso 2027-I.
for origen, destino in (("oferta_aya_con_essalud.csv", "36-oferta_aya_con_essalud.csv"),
                        ("oferta_diresa_aya.csv", "37-oferta_diresa_aya.csv"),
                        ("oferta_essalud.csv", "37-oferta_essalud.csv")):
    t = (raiz / "backend/testdata" / origen).read_text(encoding="utf-8", newline="")
    (kit / destino).write_text(t.replace("2026-II", "2027-I"), encoding="utf-8", newline="")

# Escenario 25: PDF mínimo de una página con texto, para el documento de cada resolución.
def pdf(lineas):
    contenido = "BT /F1 14 Tf 72 760 Td 18 TL " + " ".join(f"({l}) '" for l in lineas) + " ET"
    objs = [
        "<< /Type /Catalog /Pages 2 0 R >>",
        "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
        "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
        f"<< /Length {len(contenido)} >>\nstream\n{contenido}\nendstream",
        "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
    ]
    out, offs = b"%PDF-1.4\n", []
    for n, o in enumerate(objs, 1):
        offs.append(len(out))
        out += f"{n} 0 obj\n{o}\nendobj\n".encode("latin-1")
    xref = len(out)
    out += f"xref\n0 {len(objs)+1}\n0000000000 65535 f \n".encode()
    out += b"".join(f"{o:010d} 00000 n \n".encode() for o in offs)
    out += f"trailer\n<< /Size {len(objs)+1} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode()
    return out

(kit / "25-resolucion_rectificacion.pdf").write_bytes(pdf([
    "RESOLUCION SINTETICA DE PRUEBA - SIN VALOR OFICIAL",
    "RD 100-2027-DIGEP (ficticia)", "Rectificacion de la nota de un postulante del proceso 2026-II.",
    f"Alcance: Padron, clave {datos[autorizada][i_doc]}|{datos[autorizada][i_prof]}, accion Modificar."]))

# Escenario 22: verificador de firmas (misma lógica que verificar.sh, sin jq).
shutil.copyfile(verificador, kit / "22-verificar.py")

# Escenarios que intentan acciones que la web no ofrece: ayudas para la consola del navegador.
shutil.copyfile(Path(__file__).with_name("consola.js"), kit / "consola.js")

# SC-009: un archivo con 10 errores por participante, cada uno para su propio proceso (así ninguna
# carga corregida choca con la doble carga de otro participante), y la clave de respuestas.
esc = None
for n, proceso in enumerate(("2028-I", "2028-II", "2029-I"), 1):
    salida = gen / f"sc009-{proceso}"
    gen_datos(f"testdata/generados/sc009-{proceso}", "-errores-padron", "10", "-errores-oferta", "10", "-proceso", proceso)
    esc = json.loads((salida / "esperado.json").read_text(encoding="utf-8"))
    shutil.copyfile(salida / esc["archivos"]["padron_errores"], kit / "sc-009" / f"participante-{n}-proceso-{proceso}.xlsx")
    shutil.rmtree(salida)
with open(kit / "sc-009" / "clave-errores-sembrados.csv", "w", newline="", encoding="utf-8-sig") as f:
    w = csv.writer(f)
    w.writerow(["fila", "columna", "codigo_motivo"])
    for e in sorted(esc["errores_padron"], key=lambda e: e["fila"]):
        w.writerow([e["fila"], e["columna"], e["codigo"]])

print(json.dumps({
    "autorizada": f"{datos[autorizada][i_doc]}|{datos[autorizada][i_prof]}",
    "nota_autorizada": [datos[autorizada][i_nota], n_aut],
    "otra": f"{datos[otra][i_doc]}|{datos[otra][i_prof]}",
    "nota_otra": [datos[otra][i_nota], n_otra],
    "errores_oferta": len(esperado["errores_oferta"]), "errores_padron": len(esperado["errores_padron"]),
    "sc009": len(esc["errores_padron"]),
}, ensure_ascii=False))
