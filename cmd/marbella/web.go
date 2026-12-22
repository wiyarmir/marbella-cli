package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Item is one entry of a listing: a news story, an event, a job call, a notice
// or a regulation.
type Item struct {
	ID          string `json:"id,omitempty"`
	Titulo      string `json:"titulo"`
	Fecha       string `json:"fecha,omitempty"`       // as the source prints it
	Actualizado string `json:"actualizado,omitempty"` // as the source prints it
	Categoria   string `json:"categoria,omitempty"`
	Etiquetas   string `json:"etiquetas,omitempty"`
	Resumen     string `json:"resumen,omitempty"`
	URL         string `json:"url"`
}

type Adjunto struct {
	Titulo string `json:"titulo"`
	Tipo   string `json:"tipo,omitempty"`
	Tamano string `json:"tamano,omitempty"`
	Fecha  string `json:"fecha,omitempty"`
	URL    string `json:"url"`
}

type Ficha struct {
	Item
	Texto    string    `json:"texto,omitempty"`
	Adjuntos []Adjunto `json:"adjuntos"`
}

// Seccion is a category of the council's corporate site
// (ayuntamiento.marbella.es). Entries live at <Path>/<id>-<slug>.html and the
// listing at <Path>.html, 20 per page (?start=20, 40, ...).
type Seccion struct {
	Nombre string
	Path   string
	Que    string
}

var secciones = []Seccion{
	{"empleo", "/oferta-publica/empleo-publico", "Empleo público: convocatorias, bases, listas y calificaciones"},
	{"subvenciones", "/oferta-publica/subvenciones-y-becas", "Subvenciones y becas municipales"},
	{"comunicados", "/historial-de-comunicados-muncipales", "Comunicados, bandos y anuncios municipales"},
	{"ordenanzas", "/documentos/ordenanzas", "Ordenanzas municipales"},
	{"fiscales", "/documentos/ordenanzas-fiscales", "Ordenanzas fiscales (tasas e impuestos)"},
	{"reglamentos", "/documentos/reglamentos", "Reglamentos municipales"},
}

func seccion(nombre string) (Seccion, error) {
	for _, s := range secciones {
		if s.Nombre == nombre {
			return s, nil
		}
	}
	names := make([]string, len(secciones))
	for i, s := range secciones {
		names[i] = s.Nombre
	}
	return Seccion{}, fmt.Errorf("sección desconocida %q; las que hay son: %s", nombre, strings.Join(names, ", "))
}

var (
	spaces  = regexp.MustCompile(`\s+`)
	dateRe  = regexp.MustCompile(`\d{1,2} (?:de )?[A-Za-zñ]+ (?:de )?\d{4}`)
	pubRe   = regexp.MustCompile(`Publicado el\s+(` + dateRe.String() + `)`)
	updRe   = regexp.MustCompile(`Actualizado el\s+(` + dateRe.String() + `)`)
	entryRe = regexp.MustCompile(`/(\d+)-[^/]+\.html$`)
)

func clean(s string) string { return strings.TrimSpace(spaces.ReplaceAllString(s, " ")) }

func absURL(base, href string) string {
	b, err := url.Parse(base)
	if err != nil {
		return href
	}
	h, err := url.Parse(href)
	if err != nil {
		return href
	}
	return b.ResolveReference(h).String()
}

// parseListado reads the entries of a section listing, in the page's order.
// Only <main> counts: the header menus repeat the newest entries of other
// sections on every page. The block of sub-categories under the listing
// (#comprobar-vacio-cats) uses the same address shape and is skipped too.
func parseListado(html []byte, sec Seccion) ([]Item, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	items := []Item{}
	seen := map[string]bool{}
	doc.Find("main a[href]").Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		if !strings.HasPrefix(href, sec.Path+"/") {
			return
		}
		m := entryRe.FindStringSubmatch(href)
		title := clean(a.Find(".el-title").First().Text())
		if m == nil || title == "" || seen[m[1]] || a.Closest("#comprobar-vacio-cats").Length() > 0 {
			return
		}
		seen[m[1]] = true
		text := clean(a.Text())
		it := Item{ID: m[1], Titulo: title, URL: absURL(baseAyto, href)}
		if p := pubRe.FindStringSubmatch(text); p != nil {
			it.Fecha = p[1]
		}
		if u := updRe.FindStringSubmatch(text); u != nil {
			it.Actualizado = u[1]
		}
		if it.Fecha == "" {
			it.Fecha = dateRe.FindString(strings.TrimPrefix(text, title))
		}
		items = append(items, it)
	})
	return items, nil
}

func listado(sec Seccion, pagina int) ([]Item, error) {
	u := baseAyto + sec.Path + ".html"
	if pagina > 1 {
		u += "?start=" + strconv.Itoa((pagina-1)*20)
	}
	body, _, err := get(u)
	if err != nil {
		return nil, err
	}
	return parseListado(body, sec)
}

func parseFicha(html []byte, pageURL string) (*Ficha, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	f := &Ficha{Adjuntos: []Adjunto{}}
	f.URL = pageURL
	if m := entryRe.FindStringSubmatch(pageURL); m != nil {
		f.ID = m[1]
	}
	f.Titulo = clean(doc.Find("h1").First().Text())
	doc.Find(".uk-h4").Each(func(_ int, s *goquery.Selection) {
		t := clean(s.Text())
		switch {
		case strings.HasPrefix(t, "Publicado el"):
			f.Fecha = clean(strings.TrimPrefix(t, "Publicado el"))
		case strings.HasPrefix(t, "Actualizado el"):
			f.Actualizado = clean(strings.TrimPrefix(t, "Actualizado el"))
		case s.Find(`a[href^="/temas/"]`).Length() > 0:
			f.Etiquetas = t
		}
	})
	doc.Find("#documentos-adjuntos [source]").Each(func(_ int, s *goquery.Selection) {
		src, _ := s.Attr("source")
		a := Adjunto{Titulo: clean(s.Find(".el-title").Text()), URL: absURL(pageURL, src)}
		labels := s.Find(".el-meta .uk-label")
		a.Tipo = clean(labels.Eq(0).Text())
		a.Tamano = clean(labels.Eq(1).Text())
		a.Fecha = clean(labels.Eq(2).Text())
		f.Adjuntos = append(f.Adjuntos, a)
	})
	var paras []string
	doc.Find("main .uk-text-justify p").Each(func(_ int, p *goquery.Selection) {
		if t := clean(p.Text()); t != "" {
			paras = append(paras, t)
		}
	})
	f.Texto = strings.Join(paras, "\n\n")
	return f, nil
}

// ficha fetches one entry by its numeric id; the site redirects <id>-x.html to
// the canonical address.
func ficha(sec Seccion, id string) (*Ficha, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return nil, fmt.Errorf("el identificador debe ser numérico, no %q", id)
	}
	body, final, err := get(baseAyto + sec.Path + "/" + id + "-x.html")
	if err != nil {
		return nil, err
	}
	return parseFicha(body, final.String())
}

// --- portal: noticias (RSS) y agenda (HTML) ---

type rss struct {
	Items []struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Category    string `xml:"category"`
		PubDate     string `xml:"pubDate"`
	} `xml:"channel>item"`
}

func parseNoticias(feed []byte) ([]Item, error) {
	var r rss
	if err := xml.Unmarshal(feed, &r); err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(r.Items))
	for _, e := range r.Items {
		it := Item{Titulo: clean(e.Title), URL: e.Link, Categoria: clean(e.Category)}
		if t, err := time.Parse(time.RFC1123Z, e.PubDate); err == nil {
			it.Fecha = t.Format("2006-01-02 15:04")
		} else {
			it.Fecha = e.PubDate
		}
		if d, err := goquery.NewDocumentFromReader(strings.NewReader(e.Description)); err == nil {
			it.Resumen = clean(d.Text())
		}
		items = append(items, it)
	}
	return items, nil
}

// noticias returns the latest stories; the feed carries the eight most recent.
func noticias() ([]Item, error) {
	body, _, err := get(baseWeb + "/actualidad/noticias.html?format=feed&type=rss")
	if err != nil {
		return nil, err
	}
	return parseNoticias(body)
}

func parseAgenda(html []byte) ([]Item, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	var items []Item
	seen := map[string]bool{}
	doc.Find(`a[href^="/agenda/"]`).Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		title := clean(a.Find(".el-title").First().Text())
		if title == "" || seen[href] {
			return
		}
		seen[href] = true
		it := Item{Titulo: title, URL: absURL(baseWeb, href), Fecha: clean(a.Find(".el-meta").First().Text())}
		parts := a.Find(".el-content > div")
		it.Categoria = clean(parts.Eq(0).Text())
		it.Etiquetas = clean(parts.Eq(1).Text())
		items = append(items, it)
	})
	return items, nil
}

func agenda() ([]Item, error) {
	body, _, err := get(baseWeb + "/agenda.html")
	if err != nil {
		return nil, err
	}
	return parseAgenda(body)
}

// --- sede electrónica ---

type Apartado struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
}

type Tramite struct {
	ID        string     `json:"id"`
	Titulo    string     `json:"titulo"`
	SIA       string     `json:"codigo_sia,omitempty"`
	URL       string     `json:"url"`
	Tramitar  string     `json:"tramitar,omitempty"`
	Secciones []Apartado `json:"secciones"`
}

var uuidRe = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// parseTramites reads the catalogue: every procedure, alphabetically, with the
// label the sede puts next to it ("Presentación electrónica", "Plazo finalizado").
func parseTramites(html []byte) ([]Item, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	items := []Item{}
	doc.Find("li.c-items-list__item").Each(func(_ int, li *goquery.Selection) {
		a := li.Find(`a[href*="/catalog/t/"]`).First()
		href, _ := a.Attr("href")
		id := uuidRe.FindString(href)
		if id == "" {
			return
		}
		items = append(items, Item{ID: id, Titulo: clean(a.Text()), Categoria: clean(li.Find(".pill").First().Text()), URL: baseSede + "/catalog/t/" + id})
	})
	if len(items) == 0 {
		return nil, fmt.Errorf("la sede no devuelve el catálogo de trámites")
	}
	return items, nil
}

func tramites() ([]Item, error) {
	body, _, err := get(baseSede + "/dossier")
	if err != nil {
		return nil, err
	}
	return parseTramites(body)
}

// parseTramite reads a procedure page: each heading of the page becomes a
// section, and the documents it asks for are listed under theirs with "- ".
func parseTramite(html []byte, id string) (*Tramite, error) {
	// Line breaks inside a paragraph would otherwise glue two sentences together.
	html = bytes.ReplaceAll(html, []byte("<br/>"), []byte(" "))
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	root := doc.Find(".content_int")
	t := &Tramite{ID: id, URL: baseSede + "/catalog/t/" + id, Secciones: []Apartado{}}
	// An unknown id answers 200 with a "página deshabilitada" notice instead.
	t.Titulo = clean(root.Find(".detail-info h1").First().Text())
	if t.Titulo == "" {
		return nil, fmt.Errorf("la sede no tiene un trámite con el identificador %s", id)
	}
	t.SIA = clean(root.Find(".detail-info h1").Parent().Find("span").First().Text())
	if href, ok := root.Find(`a[href*="/catalog/tw/"]`).First().Attr("href"); ok {
		t.Tramitar = href
	}
	var lines []string
	flush := func() {
		if n := len(t.Secciones); n > 0 {
			t.Secciones[n-1].Texto = strings.Join(lines, "\n")
		}
		lines = nil
	}
	root.Find("h2.c-h3, .c-card-document h2, p, li:not(:has(p))").Each(func(_ int, s *goquery.Selection) {
		text := clean(s.Text())
		switch {
		case text == "":
		case s.Is("h2.c-h3"):
			flush()
			t.Secciones = append(t.Secciones, Apartado{Titulo: text})
		case len(t.Secciones) == 0:
		case s.Is("h2"):
			lines = append(lines, "- "+text)
		default:
			lines = append(lines, text)
		}
	})
	flush()
	return t, nil
}

func tramite(id string) (*Tramite, error) {
	if !uuidRe.MatchString(id) || len(id) != 36 {
		return nil, fmt.Errorf("el identificador de un trámite es el campo id de «marbella tramites», no %q", id)
	}
	body, _, err := get(baseSede + "/catalog/t/" + id)
	if err != nil {
		return nil, err
	}
	return parseTramite(body, id)
}

// parseTablon reads the sede's notice board: the most recent notices, newest
// first, each linking to its document.
func parseTablon(html []byte) ([]Item, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	items := []Item{}
	doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		a := tr.Find(`td.class_name a[href*="/preview-document/"]`).First()
		href, ok := a.Attr("href")
		if !ok {
			return
		}
		it := Item{
			ID:        clean(tr.Find("td.class_folderCode").Text()),
			Titulo:    clean(tr.Find("td.class_description").Text()),
			Categoria: clean(tr.Find("td.class_boardCategory").Text()),
			Etiquetas: clean(tr.Find("td.class_folderName").Text()),
			Resumen:   clean(a.Text()),
			URL:       href,
		}
		if it.Titulo == "" {
			it.Titulo = it.Resumen
		}
		it.Fecha = clean(tr.Find("td.class_dateFrom").Text())
		if d, err := time.Parse("02/01/2006", it.Fecha); err == nil {
			it.Fecha = d.Format("2006-01-02")
		}
		items = append(items, it)
	})
	if len(items) == 0 {
		return nil, fmt.Errorf("la sede no devuelve el tablón de anuncios")
	}
	return items, nil
}

func tablon() ([]Item, error) {
	body, _, err := get(baseSede + "/board")
	if err != nil {
		return nil, err
	}
	return parseTablon(body)
}
