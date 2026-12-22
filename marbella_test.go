package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// The fixtures in testdata/ are pages and responses captured from the live
// sites on 2026-12-22.

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestListadoEmpleo(t *testing.T) {
	sec, _ := seccion("empleo")
	items, err := parseListado(fixture(t, "empleo.html"), sec)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 19 {
		t.Fatalf("got %d entries, want 19", len(items))
	}
	var bombero *Item
	for i := range items {
		if items[i].ID == "271" {
			t.Error("sub-category 271 listed as an entry")
		}
		if items[i].ID == "5111" {
			bombero = &items[i]
		}
	}
	if bombero == nil {
		t.Fatal("entry 5111 missing")
	}
	if bombero.Titulo != "14 plazas de Bombero/a SPEIS (OEP 2024)" || bombero.Fecha != "09 Marzo 2026" || bombero.Actualizado != "01 Diciembre 2026" {
		t.Errorf("unexpected entry: %+v", *bombero)
	}
	if got := filtrar(items, "BOMBERO speis"); len(got) != 1 || got[0].ID != "5111" {
		t.Errorf("filter returned %+v", got)
	}
	if got := filtrar(items, "ordenación"); len(got) != 0 {
		t.Errorf("filter should find nothing, got %d", len(got))
	}
}

// The header menu of every page links the newest entries of other sections;
// they must not show up in a listing they do not belong to.
func TestListadoIgnoresMenus(t *testing.T) {
	sec, _ := seccion("empleo")
	items, err := parseListado(fixture(t, "ordenanzas.html"), sec)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("found %d job entries on the ordenanzas page: %+v", len(items), items)
	}
}

func TestListadoOrdenanzasYComunicados(t *testing.T) {
	sec, _ := seccion("ordenanzas")
	items, err := parseListado(fixture(t, "ordenanzas.html"), sec)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 34 {
		t.Errorf("got %d ordenanzas, want 34", len(items))
	}
	got := filtrar(items, "comercio ambulante")
	if len(got) != 1 || got[0].ID != "1917" || got[0].Fecha != "16 Marzo 2023" {
		t.Errorf("comercio ambulante: %+v", got)
	}

	sec, _ = seccion("comunicados")
	items, err = parseListado(fixture(t, "comunicados.html"), sec)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 20 {
		t.Errorf("got %d comunicados, want 20", len(items))
	}
}

func TestFicha(t *testing.T) {
	const u = "https://ayuntamiento.marbella.es/oferta-publica/empleo-publico/5111-14-plazas-de-bombero-a-speis-oep-2024.html"
	f, err := parseFicha(fixture(t, "empleo-5111.html"), u)
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != "5111" || f.Titulo != "14 plazas de Bombero/a SPEIS (OEP 2024)" || f.Fecha != "09 Marzo 2026" || f.Actualizado != "01 Diciembre 2026" {
		t.Errorf("unexpected header: %+v", f.Item)
	}
	if !strings.Contains(f.Etiquetas, "Libre concurrencia") {
		t.Errorf("tags: %q", f.Etiquetas)
	}
	if len(f.Adjuntos) == 0 {
		t.Fatal("no attachments")
	}
	a := f.Adjuntos[0]
	if a.Titulo != "Publicación BOPMA convocatoria 10 plazas Bombero" || a.Tipo != "pdf" || a.Tamano != "344 kB" || a.Fecha != "30 Enero 2025" {
		t.Errorf("first attachment: %+v", a)
	}
	if !strings.HasPrefix(a.URL, "https://ayuntamiento.marbella.es/images/media/attachments/") || !strings.HasSuffix(a.URL, ".pdf") {
		t.Errorf("attachment URL: %s", a.URL)
	}

	f, err = parseFicha(fixture(t, "empleo-5046.html"), "https://ayuntamiento.marbella.es/oferta-publica/empleo-publico/5046-x.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(f.Texto, "Escala de Administración Especial") {
		t.Errorf("text: %q", f.Texto)
	}
}

func TestNoticias(t *testing.T) {
	items, err := parseNoticias(fixture(t, "noticias.rss"))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("got %d stories, want 8", len(items))
	}
	it := items[0]
	if !strings.HasPrefix(it.Titulo, "Javier Muñoz García") || !strings.HasPrefix(it.Fecha, "2026-12-22 ") || !strings.HasPrefix(it.URL, "https://www.marbella.es/actualidad/noticias/") {
		t.Errorf("first story: %+v", it)
	}
	if strings.Contains(it.Resumen, "<") || !strings.Contains(it.Resumen, "Reyes Magos") {
		t.Errorf("summary: %q", it.Resumen)
	}
}

func TestAgenda(t *testing.T) {
	items, err := parseAgenda(fixture(t, "agenda.html"))
	if err != nil {
		t.Fatal(err)
	}
	got := filtrar(items, "marbella brilla en navidad")
	if len(got) != 1 {
		t.Fatalf("event appears %d times among %d", len(got), len(items))
	}
	e := got[0]
	if e.Fecha != "Sábado, 28 de Noviembre de 2026 - 05 Enero 2027" || e.Categoria != "Fiestas" || e.Etiquetas != "Navidades" {
		t.Errorf("event: %+v", e)
	}
}

func TestTramites(t *testing.T) {
	items, err := parseTramites(fixture(t, "sede-tramites.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 200 {
		t.Fatalf("got %d procedures, want 200", len(items))
	}
	got := filtrar(items, "alta padrón")
	if len(got) != 1 || got[0].ID != "d120f65c-c936-4a95-bd50-e7ae970ca149" || got[0].Categoria != "Presentación electrónica" {
		t.Errorf("alta padrón: %+v", got)
	}
}

func TestTramite(t *testing.T) {
	const id = "d120f65c-c936-4a95-bd50-e7ae970ca149"
	tr, err := parseTramite(fixture(t, "sede-tramite-alta-padron.html"), id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(tr.Titulo, "Solicitud de Alta o Renovación") || tr.SIA != "3106490" || !strings.HasSuffix(tr.Tramitar, "/catalog/tw/"+id) {
		t.Errorf("header: %+v", tr)
	}
	sec := map[string]string{}
	for _, s := range tr.Secciones {
		sec[s.Titulo] = s.Texto
	}
	if sec["Plazo de Resolución"] != "3 Meses" || sec["Efecto del Silencio"] != "Estimatorio" {
		t.Errorf("sections: %v", sec)
	}
	if !strings.HasPrefix(sec["Descripción"], "Este trámite permite presentar solicitudes") {
		t.Errorf("description: %q", sec["Descripción"])
	}
	if !strings.Contains(sec["Documentación Opcional"], "- Acreditación de la Titulación Poseída (Título no Universitario)") {
		t.Errorf("documents: %q", sec["Documentación Opcional"])
	}
	if !strings.Contains(sec["Normativa aplicable"], "Ley 7/1985") {
		t.Errorf("regulations: %q", sec["Normativa aplicable"])
	}
	if strings.Contains(sec["Documentación Opcional"], "veracidadEsta") {
		t.Errorf("sentences glued across a line break: %q", sec["Documentación Opcional"])
	}
	if _, err := parseTramite(fixture(t, "sede-tramite-desconocido.html"), id); err == nil {
		t.Error("a page that is not a procedure should be an error")
	}
	if _, err := tramite("5111"); err == nil {
		t.Error("a non-UUID id should be rejected")
	}
}

func TestCitaParsers(t *testing.T) {
	cs, token, err := parseCentros(fixture(t, "cita-solicitud.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 9 || cs[1].ID != "1002" || !strings.Contains(cs[1].Nombre, "Plaza de los Naranjos") || token == "" {
		t.Errorf("centres: %+v token=%q", cs, token)
	}
	ss, err := parseServicios(fixture(t, "cita-servicios.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ss) != 2 || ss[0].ID != "347" || ss[0].Nombre != "Oficina Asistencia Registro Marbella" {
		t.Errorf("services: %+v", ss)
	}
	ds, err := parseDias(fixture(t, "cita-fechas.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 12 || ds[0] != "2027-01-05" {
		t.Errorf("days: %v", ds)
	}
	hs, err := parseHuecos(fixture(t, "cita-horas.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) == 0 || hs[0] != (Hueco{"10:45", 1}) {
		t.Errorf("slots: %+v", hs)
	}
	for i := 1; i < len(hs); i++ {
		if hs[i-1].Hora >= hs[i].Hora {
			t.Errorf("slots not sorted: %+v", hs)
		}
	}
	if hs, err := parseHuecos([]byte("[]")); err != nil || len(hs) != 0 {
		t.Errorf("empty day: %v %v", hs, err)
	}
}

// Drives the cita previa client against a local server that answers like the
// real one, checking what the client sends.
func TestCitaClient(t *testing.T) {
	form := fixture(t, "cita-solicitud.html")
	_, token, _ := parseCentros(form)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "marbella-cli/") {
			t.Errorf("User-Agent %q", ua)
		}
		r.ParseForm()
		switch r.URL.Path {
		case "/":
			w.Write(form)
		case "/modules/ajaxServiciosCentro.php":
			if r.Form.Get("idCentro") != "1002" || r.Form.Get("_token") != token || r.Form.Get("dni") != "" {
				t.Errorf("services request: %v", r.Form)
			}
			w.Write(fixture(t, "cita-servicios.json"))
		case "/modules/ajaxCitaServicioFecha.php":
			if r.Form.Get("dia") != "05/01/2027" || r.Form.Get("idServicio") != "347" {
				t.Errorf("slots request: %v", r.Form)
			}
			w.Write(fixture(t, "cita-horas.json"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	defer func(old string) { baseCita = old }(baseCita)
	baseCita = srv.URL

	ss, err := citaServicios("1002")
	if err != nil || len(ss) != 2 {
		t.Fatalf("services: %v %v", ss, err)
	}
	hs, err := citaHoras("1002", "347", "2027-01-05")
	if err != nil || len(hs) == 0 {
		t.Fatalf("slots: %v %v", hs, err)
	}
	if _, err := citaHoras("1002", "347", "05/01/2027"); err == nil {
		t.Error("a non-ISO date should be rejected")
	}
	if _, err := citaDias("347"); err == nil {
		t.Error("a 404 should be an error")
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"empleo", "ver", "5111", "--json", "-q", "a b", "-p", "3"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.json || o.q != "a b" || o.pagina != 3 || strings.Join(o.args, " ") != "empleo ver 5111" {
		t.Errorf("%+v", o)
	}
	for _, bad := range [][]string{{"empleo", "-p"}, {"empleo", "-p", "0"}, {"empleo", "-p", "x"}} {
		if _, err := parseArgs(bad); err == nil {
			t.Errorf("%v should fail", bad)
		}
	}
}
