// marbella consulta lo que el Ayuntamiento de Marbella publica sin
// identificarse, desde la terminal o como servidor MCP. No es oficial.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const version = "0.1.0"

const ayuda = `marbella — el Ayuntamiento de Marbella desde la terminal (no oficial)

  marbella noticias                      Últimas noticias municipales
  marbella agenda                        Eventos destacados, en curso y próximos
  marbella empleo                        Empleo público: convocatorias y sus documentos
  marbella subvenciones                  Subvenciones y becas
  marbella comunicados                   Comunicados, bandos y anuncios
  marbella ordenanzas                    Ordenanzas municipales
  marbella fiscales                      Ordenanzas fiscales
  marbella reglamentos                   Reglamentos municipales
  marbella <sección> ver ID              Ficha con fechas y documentos adjuntos
  marbella tramites                      Catálogo de trámites de la sede electrónica
  marbella tramites ver ID               Requisitos, plazos y documentación de un trámite
  marbella cita centros                  Oficinas con cita previa
  marbella cita servicios CENTRO         Servicios de una oficina
  marbella cita dias SERVICIO            Días con citas libres
  marbella cita horas CENTRO SERVICIO AAAA-MM-DD   Horas libres de un día
  marbella mcp                           Servidor MCP por stdio

Opciones: -q TEXTO filtra por texto · -p N página del listado · --json salida JSON
`

type opts struct {
	json   bool
	q      string
	pagina int
	args   []string
}

func parseArgs(argv []string) (opts, error) {
	o := opts{pagina: 1}
	for i := 0; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "--json":
			o.json = true
		case "-q", "-p":
			if i+1 >= len(argv) {
				return o, fmt.Errorf("falta el valor de %s", a)
			}
			i++
			if a == "-q" {
				o.q = argv[i]
			} else {
				n, err := strconv.Atoi(argv[i])
				if err != nil || n < 1 {
					return o, fmt.Errorf("-p espera un número de página, no %q", argv[i])
				}
				o.pagina = n
			}
		default:
			o.args = append(o.args, a)
		}
	}
	return o, nil
}

var fold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func norm(s string) string { return fold.Replace(strings.ToLower(s)) }

// filtrar keeps the items that contain every word of q, ignoring case and accents.
func filtrar(items []Item, q string) []Item {
	words := strings.Fields(norm(q))
	if len(words) == 0 {
		return items
	}
	out := []Item{}
next:
	for _, it := range items {
		hay := norm(it.Titulo + " " + it.Resumen + " " + it.Categoria + " " + it.Etiquetas)
		for _, w := range words {
			if !strings.Contains(hay, w) {
				continue next
			}
		}
		out = append(out, it)
	}
	return out
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func printItems(items []Item, o opts) error {
	if o.json {
		if items == nil {
			items = []Item{}
		}
		return printJSON(items)
	}
	if len(items) == 0 {
		fmt.Println("Sin resultados.")
		return nil
	}
	for _, it := range items {
		head := it.Titulo
		if it.ID != "" {
			head = "[" + it.ID + "] " + head
		}
		fmt.Println(head)
		var meta []string
		for _, m := range []string{it.Fecha, it.Categoria, it.Etiquetas} {
			if m != "" {
				meta = append(meta, m)
			}
		}
		if it.Actualizado != "" {
			meta = append(meta, "actualizado "+it.Actualizado)
		}
		if len(meta) > 0 {
			fmt.Println("  " + strings.Join(meta, " · "))
		}
		fmt.Println("  " + it.URL)
	}
	return nil
}

func printFicha(f *Ficha, o opts) error {
	if o.json {
		return printJSON(f)
	}
	fmt.Println(f.Titulo)
	if f.Fecha != "" {
		fmt.Println("Publicado:   " + f.Fecha)
	}
	if f.Actualizado != "" {
		fmt.Println("Actualizado: " + f.Actualizado)
	}
	if f.Etiquetas != "" {
		fmt.Println("Etiquetas:   " + f.Etiquetas)
	}
	fmt.Println(f.URL)
	if f.Texto != "" {
		fmt.Println("\n" + f.Texto)
	}
	if len(f.Adjuntos) > 0 {
		fmt.Printf("\nDocumentos adjuntos (%d):\n", len(f.Adjuntos))
		for _, a := range f.Adjuntos {
			fmt.Printf("  %s — %s (%s, %s)\n    %s\n", a.Fecha, a.Titulo, a.Tipo, a.Tamano, a.URL)
		}
	}
	return nil
}

func run(argv []string) error {
	o, err := parseArgs(argv)
	if err != nil {
		return err
	}
	if len(o.args) == 0 || o.args[0] == "ayuda" || o.args[0] == "help" || o.args[0] == "-h" || o.args[0] == "--help" {
		fmt.Print(ayuda)
		return nil
	}
	cmd, rest := o.args[0], o.args[1:]
	switch cmd {
	case "version", "--version":
		fmt.Println(version)
		return nil
	case "mcp":
		return runMCP()
	case "noticias":
		items, err := noticias()
		if err != nil {
			return err
		}
		return printItems(filtrar(items, o.q), o)
	case "agenda":
		items, err := agenda()
		if err != nil {
			return err
		}
		return printItems(filtrar(items, o.q), o)
	case "tramites":
		if len(rest) == 2 && rest[0] == "ver" {
			t, err := tramite(rest[1])
			if err != nil {
				return err
			}
			if o.json {
				return printJSON(t)
			}
			fmt.Println(t.Titulo)
			if t.SIA != "" {
				fmt.Println("Código SIA: " + t.SIA)
			}
			fmt.Println(t.URL)
			for _, sec := range t.Secciones {
				fmt.Printf("\n%s\n%s\n", strings.ToUpper(sec.Titulo), sec.Texto)
			}
			if t.Tramitar != "" {
				fmt.Println("\nIniciar tramitación electrónica: " + t.Tramitar)
			}
			return nil
		}
		if len(rest) > 0 {
			return fmt.Errorf("uso: marbella tramites [ver ID]")
		}
		items, err := tramites()
		if err != nil {
			return err
		}
		return printItems(filtrar(items, o.q), o)
	case "cita":
		return runCita(rest, o)
	}
	sec, err := seccion(cmd)
	if err != nil {
		return fmt.Errorf("comando desconocido %q; prueba «marbella ayuda»", cmd)
	}
	if len(rest) > 0 {
		if rest[0] != "ver" || len(rest) != 2 {
			return fmt.Errorf("uso: marbella %s [ver ID]", cmd)
		}
		f, err := ficha(sec, rest[1])
		if err != nil {
			return err
		}
		return printFicha(f, o)
	}
	items, err := listado(sec, o.pagina)
	if err != nil {
		return err
	}
	return printItems(filtrar(items, o.q), o)
}

func runCita(args []string, o opts) error {
	uso := fmt.Errorf("uso: marbella cita centros | servicios CENTRO | dias SERVICIO | horas CENTRO SERVICIO AAAA-MM-DD")
	if len(args) == 0 {
		return uso
	}
	switch {
	case args[0] == "centros" && len(args) == 1:
		cs, _, err := citaCentros()
		if err != nil {
			return err
		}
		if o.json {
			return printJSON(cs)
		}
		for _, c := range cs {
			fmt.Printf("%s  %s\n", c.ID, c.Nombre)
		}
	case args[0] == "servicios" && len(args) == 2:
		ss, err := citaServicios(args[1])
		if err != nil {
			return err
		}
		if o.json {
			return printJSON(ss)
		}
		if len(ss) == 0 {
			fmt.Println("Ese centro no ofrece servicios con cita previa.")
		}
		for _, s := range ss {
			fmt.Printf("%s  %s — %s (%s)\n", s.ID, s.Nombre, s.Descripcion, s.Ubicacion)
		}
	case args[0] == "dias" && len(args) == 2:
		ds, err := citaDias(args[1])
		if err != nil {
			return err
		}
		if o.json {
			return printJSON(ds)
		}
		if len(ds) == 0 {
			fmt.Println("Sin días con citas libres.")
		}
		for _, d := range ds {
			fmt.Println(d)
		}
	case args[0] == "horas" && len(args) == 4:
		hs, err := citaHoras(args[1], args[2], args[3])
		if err != nil {
			return err
		}
		if o.json {
			return printJSON(hs)
		}
		if len(hs) == 0 {
			fmt.Println("Sin horas libres ese día.")
		}
		for _, h := range hs {
			fmt.Printf("%s  (%d libres)\n", h.Hora, h.Libres)
		}
		fmt.Println("\nPara reservar: " + citaForm())
	default:
		return uso
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "marbella:", err)
		os.Exit(1)
	}
}
