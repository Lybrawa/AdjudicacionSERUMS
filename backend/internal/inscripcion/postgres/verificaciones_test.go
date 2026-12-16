package postgres_test

import (
	"context"
	"testing"

	"serums/backend/internal/auditoria"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/tests/testutil"
)

func TestVerificacionSimuladaSeRecuperaSinReenviar(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	id, _ := prepararProceso(t, b)
	_, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, id, 1, auditoria.Entrada{
		Usuario: "admin", Accion: "ABRIR_INSCRIPCION", ElementoTipo: "proceso", ElementoID: id})
	if err != nil {
		t.Fatal(err)
	}
	prepararColaRevision(ctx, t, b, id, "0000000000000000000000000000000000000000000000000000000000000000", testutil.Cifrador(t).Cifrar([]byte("{}")))
	b.EjecutarSQL(t,
		`INSERT INTO verificacion_inscripcion (expediente_id,fuente)
            SELECT id,fuente FROM expediente_inscripcion CROSS JOIN unnest(ARRAY['identidad','título','colegiatura']) AS fuente WHERE usuario='titular0'`,
		`INSERT INTO respuesta_simulada_inscripcion(usuario,fuente,resultado)
            VALUES ('titular0','identidad','FAVORABLE'),('titular0','título','INDISPONIBLE'),('titular0','colegiatura','IMPEDIMENTO')`)
	servicio := inscripcionpg.VerificacionesSimuladas{Pool: b.API}
	if err := servicio.Atender(ctx); err != nil {
		t.Fatal(err)
	}
	revisar := func(fuente, esperado string, intentos int) {
		t.Helper()
		var estado string
		var n int
		var persistida bool
		err := b.API.QueryRow(ctx, `SELECT estado,intentos,resuelta_en IS NOT NULL
            FROM verificacion_inscripcion WHERE fuente=$1`, fuente).Scan(&estado, &n, &persistida)
		if err != nil || estado != esperado || n != intentos || persistida != (esperado != "PENDIENTE") {
			t.Fatalf("%s: estado=%s intentos=%d persistida=%t error=%v", fuente, estado, n, persistida, err)
		}
	}
	revisar("identidad", "FAVORABLE", 1)
	revisar("título", "PENDIENTE", 1)
	revisar("colegiatura", "IMPEDIMENTO", 1)
	if err := servicio.Atender(ctx); err != nil {
		t.Fatal(err)
	}
	revisar("título", "PENDIENTE", 1)
	b.EjecutarSQL(t,
		`UPDATE respuesta_simulada_inscripcion SET resultado='FAVORABLE' WHERE fuente='título'`,
		`UPDATE verificacion_inscripcion SET proximo_intento=NOW()-interval '1 minute' WHERE estado='PENDIENTE'`)
	if err := servicio.Atender(ctx); err != nil {
		t.Fatal(err)
	}
	revisar("título", "FAVORABLE", 2)
	revisar("identidad", "FAVORABLE", 1)
	var cargos int
	if err := b.API.QueryRow(ctx, `SELECT COUNT(*) FROM cargo_inscripcion c
        JOIN expediente_inscripcion e ON e.id=c.expediente_id WHERE e.usuario='titular0'`).Scan(&cargos); err != nil || cargos != 1 {
		t.Fatalf("cargo alterado: %d %v", cargos, err)
	}
}
