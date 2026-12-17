package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/auditoria"
	correccionpg "serums/backend/internal/correccion/postgres"
	"serums/backend/internal/inscripcion/casosdeuso"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func prepararProceso(t *testing.T, b *testutil.BaseDePrueba) (string, string) {
	t.Helper()
	ctx := context.Background()
	crearID := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := b.Duenio.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := crearID(`INSERT INTO proceso (anio, periodo, estado, creado_por)
        VALUES (2026, 'II', 'LISTO_PARA_CONVOCAR', 'admin-prueba') RETURNING id`)
	conf := crearID(`INSERT INTO configuracion_version (proceso_id, numero, creado_por)
        VALUES ($1, 1, 'admin-prueba') RETURNING id`, id)
	carga := crearID(`INSERT INTO carga (proceso_id, tipo, nombre_archivo, formato, tamano_bytes, estado, subido_por)
        VALUES ($1, 'PADRON', 'padron.csv', 'CSV', 0, 'APROBADA', 'admin-prueba') RETURNING id`, id)
	padron := crearID(`INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id)
        VALUES ($1, 1, 'APROBADO', 'RESTAURACION', $2) RETURNING id`, id, carga)
	res := crearID(`INSERT INTO resolucion (proceso_id, numero, fecha, tipo, motivo, documento,
        documento_nombre, documento_sha256, registrada_por)
        VALUES ($1, 'RES-003-TEST', CURRENT_DATE, 'RECTIFICACION', 'prueba', 'x'::bytea,
        'prueba.pdf', repeat('0', 64), 'admin-prueba') RETURNING id`, id)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, calculada_por)
        VALUES ($1, 1, 'CONFIGURACION', $2, repeat('0',64), 'x'::bytea, 'admin-prueba'),
               ($1, 1, 'PADRON', $3, repeat('0',64), 'x'::bytea, 'admin-prueba')`, id, conf, padron); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin)
        VALUES ($1, 'INSCRIPCION', NOW() - interval '1 hour', NOW() + interval '1 hour'),
               ($1, 'SUBSANACION_OBSERVACIONES', NOW() + interval '2 hour', NOW() + interval '3 hour'),
               ($1, 'PUBLICACION_APTOS_NO_APTOS', NOW() + interval '4 hour', NOW() + interval '5 hour')`, conf); err != nil {
		t.Fatal(err)
	}
	return id, res
}

func TestAperturaPersistidaYVetoDeReapertura(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	id, res := prepararProceso(t, b)
	repo := inscripcionpg.Aperturas{Pool: b.API}
	entrada := auditoria.Entrada{Usuario: "admin-prueba", Rol: "administrador_funcional",
		Accion: casosdeuso.AccionAbrir, ElementoTipo: "proceso", ElementoID: id}

	fecha, err := repo.FechaApertura(ctx, id)
	if err != nil || fecha != nil {
		t.Fatalf("estado inicial: %v, %v", fecha, err)
	}
	apertura, err := repo.Abrir(ctx, id, 1, entrada)
	if err != nil || apertura.Version != 2 || apertura.ProcesoID != id {
		t.Fatalf("no se registró correctamente la apertura: %+v, %v", apertura, err)
	}
	fecha, err = repo.FechaApertura(ctx, id)
	if err != nil || fecha == nil || fecha.UTC().Format(time.RFC3339Nano) != apertura.AbiertaEn {
		t.Fatalf("estado persistido: %v, %v", fecha, err)
	}
	comprobar := func(err error) {
		t.Helper()
		rechazo, ok := proceso.ComoRechazo(err)
		if !ok || rechazo.Codigo != "INSCRIPCION_YA_ABIERTA" {
			t.Fatalf("esperaba INSCRIPCION_YA_ABIERTA, obtuve %v", err)
		}
	}
	_, err = repo.Abrir(ctx, id, 2, entrada)
	comprobar(err)
	comprobar(plataforma.EnTransaccion(ctx, b.API, func(tx pgx.Tx) error {
		_, err := (correccionpg.Reaperturas{Tx: tx}).Insertar(ctx, id, res, "admin-prueba")
		return err
	}))
}
