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
	return Seccion{}, fmt.Errorf("sección desconocida %q", nombre)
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

type Tramites struct {
	Aviso      string   `json:"aviso"`
	URL        string   `json:"url"`
	Destacados []string `json:"destacados"`
	Areas      []string `json:"areas"`
}

const avisoSede = "La sede electrónica prohíbe en su robots.txt la consulta automática de todo salvo su portada, así que solo se listan las áreas del catálogo y los trámites destacados. Los requisitos y la documentación de cada trámite se consultan en la propia sede."

func parseTramites(html []byte) (*Tramites, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	t := &Tramites{Aviso: avisoSede, URL: baseSede + "/info.0", Destacados: []string{}, Areas: []string{}}
	// Catalogue links carry an opaque per-session token; the areas are the ones
	// whose label is written in capitals.
	doc.Find(`a[href^="?x="]`).Each(func(_ int, a *goquery.Selection) {
		label := clean(a.Text())
		switch {
		case label == "" || label == "Identifícate" || label == "Castellano":
		case label == strings.ToUpper(label):
			t.Areas = append(t.Areas, strings.TrimSpace(strings.TrimPrefix(label, "_")))
		default:
			t.Destacados = append(t.Destacados, label)
		}
	})
	if len(t.Areas) == 0 {
		return nil, fmt.Errorf("la portada de la sede no trae el catálogo de trámites")
	}
	return t, nil
}

func tramites() (*Tramites, error) {
	body, _, err := get(baseSede + "/info.0")
	if err != nil {
		return nil, err
	}
	return parseTramites(body)
}
