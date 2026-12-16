package postgres_test

import (
	"bytes"
	"context"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion/casosdeuso"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func TestBorradorPrivadoVersionado(t *testing.T) {
	b := testutil.Postgres(t)
	id, _ := prepararProceso(t, b)
	ctx := context.Background()
	_, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, id, 1, auditoria.Entrada{
		Usuario: "admin", Accion: casosdeuso.AccionAbrir, ElementoTipo: "proceso", ElementoID: id,
	})
	if err != nil {
		t.Fatal(err)
	}
	b.EjecutarSQL(t,
		"INSERT INTO identidad_postulante (usuario,tipo_documento,numero_documento) VALUES ('postulante.prueba','DNI','12345678'),('otra.prueba','DNI','23456789')",
		`INSERT INTO postulante_habilitado (carga_id,fila_origen,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion_codigo,nota,nacio_en_extranjero)
          SELECT pv.carga_a_id,1,'DNI','12345678','Prueba','','Ana',(SELECT codigo FROM profesion ORDER BY codigo LIMIT 1),15,false FROM padron_version pv`)
	repo := inscripcionpg.Postulantes{Pool: b.API, Cifrador: testutil.Cifrador(t)}
	svc := casosdeuso.Postulantes{Repo: repo}
	perfil, err := svc.Perfil(ctx, id, "postulante.prueba")
	if err != nil || perfil.Nombre != "Ana Prueba" || perfil.Documento == "12345678" || len(perfil.Profesiones) != 1 {
		t.Fatalf("perfil incorrecto: %+v %v", perfil, err)
	}
	if _, err = svc.Perfil(ctx, id, "otra.prueba"); err == nil {
		t.Fatal("la cuenta ajena vio el padrón")
	}
	d := casosdeuso.Datos{Profesion: perfil.Profesiones[0], Correo: "ana@example.test", Paso: 2}
	guardado, err := svc.Guardar(ctx, id, "postulante.prueba", d, 0, "clave-1")
	if err != nil {
		t.Fatal(err)
	}
	leido, err := svc.Borrador(ctx, id, "postulante.prueba")
	if err != nil || leido.ID != guardado.ID || leido.Version != guardado.Version || leido.Datos != d {
		t.Fatalf("borrador leído: %+v %v", leido, err)
	}
	var cifrado []byte
	if err := b.Duenio.QueryRow(ctx, "SELECT contacto_cifrado FROM expediente_inscripcion WHERE id=$1", leido.ID).Scan(&cifrado); err != nil || bytes.Contains(cifrado, []byte(d.Correo)) {
		t.Fatalf("contacto sin cifrar o ausente: %v", err)
	}
	if _, err := svc.Borrador(ctx, id, "otra.prueba"); err == nil {
		t.Fatal("la cuenta ajena leyó el borrador")
	}
	repetido, err := svc.Guardar(ctx, id, "postulante.prueba", d, 0, "clave-1")
	if err != nil || repetido.ID != guardado.ID || repetido.Version != guardado.Version || repetido.Datos != guardado.Datos {
		t.Fatalf("reintento alteró el borrador: %+v %v", repetido, err)
	}
	d.Celular = "999123456"
	if _, err := svc.Guardar(ctx, id, "postulante.prueba", d, 1, "clave-1"); err == nil {
		t.Fatal("aceptó una clave reutilizada con otro contenido")
	}
	actualizado, err := svc.Guardar(ctx, id, "postulante.prueba", d, 1, "clave-2")
	if err != nil || actualizado.Version != 2 || actualizado.ID != guardado.ID {
		t.Fatalf("edición inesperada: %+v %v", actualizado, err)
	}
	_, err = svc.Guardar(ctx, id, "postulante.prueba", d, 1, "clave-3")
	if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "VERSION_DESACTUALIZADA" {
		t.Fatalf("esperaba rechazo por versión: %v", err)
	}
}
