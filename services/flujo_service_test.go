package services

import (
	"testing"

	"github.com/udistrital/syllabus_mid/models"
)

func TestBuildDraftPayloadDesdeActivo(t *testing.T) {
	origen := map[string]any{
		"_id":                     "abc",
		"version":                 float64(3),
		"syllabus_actual":         true,
		"estado":                  "activo",
		"syllabus_code":           "uuid-1",
		"espacio_academico_id":    float64(3401),
		"proyecto_curricular_ids": []any{float64(375)},
		"plan_estudios_ids":       []any{float64(12)},
		"justificacion":           "contenido previo",
		"seguimiento":             map[string]any{"numeroActa": "123"},
	}
	req := models.AsignarRequest{
		SyllabusCode: "uuid-1",
		FechaLimite:  "2026-11-30",
	}
	coord := models.Identidad{TerceroId: 887, Documento: "79456789", NombreCompleto: "Coord X"}
	docente := models.Identidad{TerceroId: 1042, Documento: "80111222", NombreCompleto: "Docente Y"}

	payload := buildDraftPayload(origen, req, coord, docente)

	if payload["estado"] != models.EstadoAsignado {
		t.Fatalf("estado esperado asignado, got %v", payload["estado"])
	}
	if _, ok := payload["version"]; ok {
		t.Fatalf("no debe conservar version")
	}
	if _, ok := payload["syllabus_actual"]; ok {
		t.Fatalf("no debe conservar syllabus_actual")
	}
	if _, ok := payload["_id"]; ok {
		t.Fatalf("no debe conservar _id")
	}
	if _, ok := payload["seguimiento"]; ok {
		t.Fatalf("no debe conservar seguimiento")
	}
	if payload["justificacion"] != "contenido previo" {
		t.Fatalf("debe conservar el contenido previo")
	}

	flujo, ok := payload["flujo"].(map[string]any)
	if !ok {
		t.Fatalf("debe incluir flujo")
	}
	if flujo["asignado_a"] != 1042 || flujo["fecha_limite"] != "2026-11-30" {
		t.Fatalf("flujo inesperado: %v", flujo)
	}
}

func TestBuildSeguimientoEnRevision(t *testing.T) {
	original := map[string]any{
		"elaboro":       "Docente Y",
		"fecha_elaboro": "2026-10-01T10:00:00Z",
		"numeroActa":    "",
	}
	resultado := buildSeguimientoEnRevision(original, "2026-10-13T12:00:00Z")

	if resultado["fechaRevisionConsejo"] != "2026-10-13T12:00:00Z" {
		t.Fatalf("debe fijar fechaRevisionConsejo")
	}
	if resultado["elaboro"] != "Docente Y" || resultado["fecha_elaboro"] != "2026-10-01T10:00:00Z" {
		t.Fatalf("debe preservar los campos previos del seguimiento")
	}
	if _, mutado := original["fechaRevisionConsejo"]; mutado {
		t.Fatalf("no debe mutar el mapa original")
	}
}

func TestMarcaAguaTexto(t *testing.T) {
	if got := marcaAguaTexto(models.EstadoEnRevision); got != "EN REVISIÓN" {
		t.Fatalf("en_revision inesperado: %q", got)
	}
	for _, estado := range []string{models.EstadoAsignado, models.EstadoRechazado, models.EstadoExpirado} {
		if got := marcaAguaTexto(estado); got != "BORRADOR" {
			t.Fatalf("%s inesperado: %q", estado, got)
		}
	}
}

func TestBuildPropuestaPayloadPreFlujo(t *testing.T) {
	req := models.CrearPropuestaRequest{
		Documento:              "79456789",
		PropuestaNombre:        "Introducción a la Programación",
		PropuestaCreditos:      3,
		PropuestaHTD:           48,
		PropuestaHTC:           96,
		PropuestaHTA:           0,
		PropuestaTipo:          "ASIGNATURA",
		PropuestaClasificacion: "Básica",
		PropuestaAreaFormacion: "Tecnológica",
		PropuestaModalidad:     "Presencial",
		PropuestaCaracter:      "Teórico-práctica",
		ProyectoCurricularIds:  []int{375},
		PlanEstudiosIds:        []int{12},
	}
	coord := models.Identidad{TerceroId: 887, Documento: "79456789", NombreCompleto: "Coord X"}

	payload := buildPropuestaPayload(req, coord)

	if payload["es_propuesta"] != true {
		t.Fatalf("debe marcarse como es_propuesta")
	}
	if payload["espacio_academico_id"] != 0 {
		t.Fatalf("el espacio académico debe quedar en 0, got %v", payload["espacio_academico_id"])
	}
	if payload["activo"] != false {
		t.Fatalf("la propuesta no se publica: activo debe ser false")
	}
	if _, ok := payload["estado"]; ok {
		t.Fatalf("la propuesta es pre-flujo: no debe llevar estado")
	}
	if _, ok := payload["flujo"]; ok {
		t.Fatalf("no debe usar el bloque flujo del proceso oficial")
	}
	// La creación es sin asignación: se decide desde el listado.
	if _, ok := payload["asignacion"]; ok {
		t.Fatalf("la creación no debe incluir asignacion")
	}
	if payload["propuesta_nombre"] != req.PropuestaNombre {
		t.Fatalf("nombre inesperado: %v", payload["propuesta_nombre"])
	}
	if payload["propuesta_htd"] != 48 || payload["propuesta_htc"] != 96 || payload["propuesta_hta"] != 0 {
		t.Fatalf("caracterización de horas inesperada: %v %v %v",
			payload["propuesta_htd"], payload["propuesta_htc"], payload["propuesta_hta"])
	}
	if payload["propuesta_clasificacion"] != "Básica" {
		t.Fatalf("clasificación inesperada: %v", payload["propuesta_clasificacion"])
	}
	if payload["creado_por"] != 887 {
		t.Fatalf("creado_por inesperado: %v", payload["creado_por"])
	}
}

func TestBuildAsignacionPropuesta(t *testing.T) {
	req := models.AsignarPropuestaDocenteRequest{
		Documento:        "79456789",
		DocumentoDocente: "80111222",
		FechaLimite:      "2027-01-31",
		Observacion:      "Por favor revisar la bibliografía",
	}
	coord := models.Identidad{TerceroId: 887, Documento: "79456789", NombreCompleto: "Coord X"}
	docente := &models.Tercero{Id: 1042}

	asignacion := buildAsignacionPropuesta(req, coord, docente)

	if asignacion["asignado_a"] != 1042 || asignacion["asignado_a_documento"] != "80111222" {
		t.Fatalf("docente inesperado: %v", asignacion)
	}
	if asignacion["asignado_por"] != 887 || asignacion["asignado_por_documento"] != "79456789" {
		t.Fatalf("coordinador inesperado: %v", asignacion)
	}
	if asignacion["fecha_limite"] != "2027-01-31" {
		t.Fatalf("fecha límite inesperada: %v", asignacion["fecha_limite"])
	}
	if asignacion["fecha_asignacion"] == "" {
		t.Fatalf("debe registrar la fecha de asignación")
	}
	if asignacion["observacion"] != req.Observacion {
		t.Fatalf("observación inesperada: %v", asignacion["observacion"])
	}
}
