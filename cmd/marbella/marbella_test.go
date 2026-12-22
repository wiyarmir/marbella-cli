package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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

func TestTablon(t *testing.T) {
	items, err := parseTablon(fixture(t, "sede-tablon.html"))
	if err != nil {
		t.Fatal(err)
	}
	it := items[1]
	if it.ID != "113075/2026" || it.Fecha != "2026-12-21" || it.Etiquetas != "Licencias de Transporte" || it.Resumen != "ANUNCIO EXAMEN TAXI FEBRERO 2027" ||
		it.URL != "https://marbella.sedelectronica.es/preview-document/cc88712a-b813-45d3-8b13-1f78395a4100" {
		t.Errorf("second notice: %+v", it)
	}
	if got := filtrar(items, "taxi"); len(got) == 0 {
		t.Error("search by description found nothing")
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
	o, err := parseArgs([]string{"empleo", "ver", "5111", "--json", "-q", "a b", "--pagina=3", "-n", "5"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.json || o.q != "a b" || o.pagina != 3 || o.limite != 5 || strings.Join(o.args, " ") != "empleo ver 5111" {
		t.Errorf("%+v", o)
	}
	if o, _ := parseArgs([]string{"empleo", "--help"}); !o.ayuda {
		t.Error("--help after a command should ask for help")
	}
	if o, _ := parseArgs([]string{"--", "-q"}); len(o.args) != 1 || o.args[0] != "-q" {
		t.Errorf("-- should end the options: %+v", o)
	}
	for _, bad := range [][]string{{"empleo", "-p"}, {"empleo", "-p", "0"}, {"empleo", "-n", "x"}, {"empleo", "--jsno"}} {
		_, err := parseArgs(bad)
		if !errors.As(err, &usoError{}) {
			t.Errorf("%v should be a usage error, got %v", bad, err)
		}
	}
}

func TestRunUsageErrors(t *testing.T) {
	for _, bad := range [][]string{{"nada"}, {"cita"}, {"cita", "horas", "1002"}, {"empleo", "ver"}, {"tramites", "x"}} {
		if err := run(bad); !errors.As(err, &usoError{}) {
			t.Errorf("%v should be a usage error, got %v", bad, err)
		}
	}
}

func TestItemsLimit(t *testing.T) {
	list, _ := parseTramites(fixture(t, "sede-tramites.html"))
	out := items(list, "", 0)
	if out.Total != 200 || len(out.Items) != limitePorDefecto || out.Aviso == "" {
		t.Errorf("default limit: total=%d items=%d aviso=%q", out.Total, len(out.Items), out.Aviso)
	}
	out = items(list, "empadronamiento", 0)
	if out.Total != 3 || len(out.Items) != 3 || out.Aviso != "" {
		t.Errorf("search: %+v", out)
	}
	if out := items(nil, "", 0); out.Items == nil {
		t.Error("an empty result must be an empty list, not null")
	}
}

// Talks to the server the way a client does, over an in-memory transport.
func TestMCPServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dossier" {
			w.Write(fixture(t, "sede-tramites.html"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	defer func(old string) { baseSede = old }(baseSede)
	baseSede = srv.URL

	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	ss, err := newServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 11 {
		t.Errorf("got %d tools, want 11", len(tools.Tools))
	}
	for _, tl := range tools.Tools {
		if !strings.HasPrefix(tl.Name, "marbella_") || tl.Description == "" || tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("tool %s lacks a prefix, a description or the read-only hint", tl.Name)
		}
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "marbella_tramites", Arguments: map[string]any{"buscar": "vados"}})
	if err != nil || res.IsError {
		t.Fatalf("marbella_tramites: %v %+v", err, res)
	}
	if text := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, "Vados (Autorizaciones") {
		t.Errorf("result: %s", text)
	}

	// A wrong argument comes back as a tool error the model can read and fix.
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "marbella_listado", Arguments: map[string]any{"seccion": "nope"}})
	if err != nil || !res.IsError {
		t.Fatalf("unknown section should be a tool error: %v %+v", err, res)
	}
	if text := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, "ordenanzas") {
		t.Errorf("the error should list the valid sections: %s", text)
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"0.2.1", "0.2.0", true}, {"0.10.0", "0.9.9", true}, {"1.0.0", "0.99.99", true}, {"v0.3.0", "0.2.1", true},
		{"0.2.1", "0.2.1", false}, {"0.2.0", "0.2.1", false},
		{"0.2.1", "dev", false}, {"", "0.2.1", false}, {"0.2.1", "0.0.0-20261222150130-95bfc0e8de5b", false},
	} {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestUpdateNotice(t *testing.T) {
	calls, status := 0, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(status)
		w.Write([]byte(`{"tag_name":"v9.0.0"}`))
	}))
	defer srv.Close()
	defer func(u, v string) { latestURL, version = u, v }(latestURL, version)
	latestURL, version = srv.URL, "0.2.1"
	cache := t.TempDir() + "/sub/latest.json"
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	if msg := updateNotice(cache, now); !strings.Contains(msg, "9.0.0") || !strings.Contains(msg, "0.2.1") {
		t.Errorf("notice: %q", msg)
	}
	if msg := updateNotice(cache, now.Add(time.Hour)); msg == "" || calls != 1 {
		t.Errorf("within a day the remembered answer is used: calls=%d msg=%q", calls, msg)
	}
	if updateNotice(cache, now.Add(25*time.Hour)); calls != 2 {
		t.Errorf("after a day it asks again: calls=%d", calls)
	}
	version = "9.0.0"
	if msg := updateNotice(cache, now.Add(26*time.Hour)); msg != "" {
		t.Errorf("no notice when up to date: %q", msg)
	}

	// A failed lookup is remembered, so it is not retried on every command.
	status, version = http.StatusInternalServerError, "0.2.1"
	cache2 := t.TempDir() + "/latest.json"
	updateNotice(cache2, now)
	before := calls
	if msg := updateNotice(cache2, now.Add(time.Minute)); msg != "" || calls != before {
		t.Errorf("failed lookup: msg=%q calls %d -> %d", msg, before, calls)
	}
}
