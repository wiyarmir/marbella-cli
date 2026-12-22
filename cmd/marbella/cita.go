package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Cita previa (citaprevia.marbella.es, a CIGES install). Everything here is the
// read-only part of its booking form: offices, the services of an office, the
// days with free appointments and the free times of a day. Booking asks for a
// name and DNI and is left to the person, on the site.

type Centro struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

type Servicio struct {
	ID          string `json:"id"`
	Centro      string `json:"centro"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion,omitempty"`
	Ubicacion   string `json:"ubicacion,omitempty"`
}

type Hueco struct {
	Hora   string `json:"hora"`
	Libres int    `json:"libres"`
}

func citaForm() string { return baseCita + "/?seccion=citaPrevia&subSeccion=solicitud" }

func parseCentros(html []byte) ([]Centro, string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, "", err
	}
	token, _ := doc.Find("#csrf-token").Attr("value")
	var cs []Centro
	doc.Find("select#centro option").Each(func(_ int, o *goquery.Selection) {
		if v, _ := o.Attr("value"); v != "" {
			cs = append(cs, Centro{ID: v, Nombre: clean(o.Text())})
		}
	})
	if len(cs) == 0 {
		return nil, "", fmt.Errorf("el formulario de cita previa no lista ningún centro")
	}
	return cs, token, nil
}

func citaCentros() ([]Centro, string, error) {
	body, _, err := get(citaForm())
	if err != nil {
		return nil, "", err
	}
	return parseCentros(body)
}

func parseServicios(body []byte) ([]Servicio, error) {
	var raw []struct {
		ID          string `json:"id"`
		Centro      string `json:"idCentro"`
		Nombre      string `json:"nombre"`
		Descripcion string `json:"descripcion"`
		Ubicacion   string `json:"ubicacion"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("respuesta inesperada de cita previa: %w", err)
	}
	out := make([]Servicio, 0, len(raw))
	for _, r := range raw {
		out = append(out, Servicio{r.ID, r.Centro, clean(r.Nombre), clean(r.Descripcion), clean(r.Ubicacion)})
	}
	return out, nil
}

func citaServicios(centro string) ([]Servicio, error) {
	_, token, err := citaCentros() // opens the session the token belongs to
	if err != nil {
		return nil, err
	}
	body, err := postForm(baseCita+"/modules/ajaxServiciosCentro.php", citaForm(),
		url.Values{"idCentro": {centro}, "dni": {""}, "mail": {""}, "_token": {token}})
	if err != nil {
		return nil, err
	}
	return parseServicios(body)
}

// parseDias turns the site's dd/mm/yyyy list into ISO dates.
func parseDias(body []byte) ([]string, error) {
	var raw []string
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("respuesta inesperada de cita previa: %w", err)
	}
	out := make([]string, 0, len(raw))
	for _, d := range raw {
		t, err := time.Parse("02/01/2006", d)
		if err != nil {
			return nil, err
		}
		out = append(out, t.Format("2006-01-02"))
	}
	return out, nil
}

func citaDias(servicio string) ([]string, error) {
	body, err := postForm(baseCita+"/modules/ajaxFechasServicios.php", citaForm(), url.Values{"idServicio": {servicio}})
	if err != nil {
		return nil, err
	}
	return parseDias(body)
}

func parseHuecos(body []byte) ([]Hueco, error) {
	out := []Hueco{}
	if s := strings.TrimSpace(string(body)); s == "[]" || s == "0" || s == `"0"` {
		return out, nil
	}
	var raw map[string]struct {
		Cantidad int    `json:"cantidad"`
		Hora     string `json:"hora"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("respuesta inesperada de cita previa: %w", err)
	}
	for _, h := range raw {
		if h.Cantidad > 0 {
			out = append(out, Hueco{h.Hora, h.Cantidad})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hora < out[j].Hora })
	return out, nil
}

// citaHoras lists the free times of a service on a day given as YYYY-MM-DD.
func citaHoras(centro, servicio, dia string) ([]Hueco, error) {
	t, err := time.Parse("2006-01-02", dia)
	if err != nil {
		return nil, fmt.Errorf("la fecha debe ser AAAA-MM-DD, no %q", dia)
	}
	body, err := postForm(baseCita+"/modules/ajaxCitaServicioFecha.php", citaForm(),
		url.Values{"idCentro": {centro}, "idServicio": {servicio}, "dia": {t.Format("02/01/2006")}})
	if err != nil {
		return nil, err
	}
	return parseHuecos(body)
}
