package main

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Every tool only reads public pages.
func tool(name, desc string) *mcp.Tool {
	return &mcp.Tool{Name: name, Description: desc, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
}

type buscarIn struct {
	Buscar string `json:"buscar,omitempty" jsonschema:"palabras que deben aparecer en el título o el resumen; vacío para todo"`
}

type listadoIn struct {
	Seccion string `json:"seccion" jsonschema:"una de: empleo, subvenciones, comunicados, ordenanzas, fiscales, reglamentos"`
	Buscar  string `json:"buscar,omitempty" jsonschema:"palabras que deben aparecer en el título; vacío para todo"`
	Pagina  int    `json:"pagina,omitempty" jsonschema:"página del listado, 20 entradas por página; por defecto 1"`
}

type fichaIn struct {
	Seccion string `json:"seccion" jsonschema:"la sección del listado donde aparece la entrada"`
	ID      string `json:"id" jsonschema:"identificador numérico de la entrada, el campo id del listado"`
}

type tramiteIn struct {
	ID string `json:"id" jsonschema:"identificador del trámite, el campo id de marbella_tramites"`
}

type centroIn struct {
	Centro string `json:"centro" jsonschema:"id del centro, de marbella_cita_centros"`
}

type servicioIn struct {
	Servicio string `json:"servicio" jsonschema:"id del servicio, de marbella_cita_servicios"`
}

type horasIn struct {
	Centro   string `json:"centro" jsonschema:"id del centro"`
	Servicio string `json:"servicio" jsonschema:"id del servicio"`
	Fecha    string `json:"fecha" jsonschema:"día en formato AAAA-MM-DD, uno de los que devuelve marbella_cita_dias"`
}

type itemsOut struct {
	Items []Item `json:"items"`
}

type centrosOut struct {
	Centros []Centro `json:"centros"`
}

type serviciosOut struct {
	Servicios []Servicio `json:"servicios"`
}

type diasOut struct {
	Dias []string `json:"dias"`
}

type horasOut struct {
	Horas    []Hueco `json:"horas"`
	Reservar string  `json:"reservar"`
}

func items(list []Item, q string) itemsOut {
	list = filtrar(list, q)
	if list == nil {
		list = []Item{}
	}
	return itemsOut{list}
}

func runMCP() error {
	s := mcp.NewServer(&mcp.Implementation{Name: "marbella-cli", Version: version}, nil)

	mcp.AddTool(s, tool("marbella_noticias", "Últimas noticias del Ayuntamiento de Marbella (las ocho más recientes), con fecha, resumen y enlace."),
		func(_ context.Context, _ *mcp.CallToolRequest, in buscarIn) (*mcp.CallToolResult, itemsOut, error) {
			list, err := noticias()
			return nil, items(list, in.Buscar), err
		})

	mcp.AddTool(s, tool("marbella_agenda", "Agenda municipal de Marbella: eventos destacados, en curso y próximos, con fechas, categoría y enlace."),
		func(_ context.Context, _ *mcp.CallToolRequest, in buscarIn) (*mcp.CallToolResult, itemsOut, error) {
			list, err := agenda()
			return nil, items(list, in.Buscar), err
		})

	mcp.AddTool(s, tool("marbella_listado", "Listado de una sección de la web del Ayuntamiento de Marbella: empleo (empleo público y oposiciones), subvenciones, comunicados (bandos y anuncios), ordenanzas, fiscales (ordenanzas fiscales) o reglamentos."),
		func(_ context.Context, _ *mcp.CallToolRequest, in listadoIn) (*mcp.CallToolResult, itemsOut, error) {
			sec, err := seccion(in.Seccion)
			if err != nil {
				return nil, itemsOut{}, err
			}
			list, err := listado(sec, max(in.Pagina, 1))
			return nil, items(list, in.Buscar), err
		})

	mcp.AddTool(s, tool("marbella_ficha", "Ficha de una entrada de marbella_listado: fechas de publicación y actualización, texto y documentos adjuntos (bases, edictos, listas, texto de la ordenanza) con su enlace."),
		func(_ context.Context, _ *mcp.CallToolRequest, in fichaIn) (*mcp.CallToolResult, *Ficha, error) {
			sec, err := seccion(in.Seccion)
			if err != nil {
				return nil, nil, err
			}
			f, err := ficha(sec, in.ID)
			return nil, f, err
		})

	mcp.AddTool(s, tool("marbella_tramites", "Catálogo de trámites de la sede electrónica de Marbella (unos 200: padrón, licencias, tributos, vados...). Devuelve el id de cada uno para marbella_tramite."),
		func(_ context.Context, _ *mcp.CallToolRequest, in buscarIn) (*mcp.CallToolResult, itemsOut, error) {
			list, err := tramites()
			return nil, items(list, in.Buscar), err
		})

	mcp.AddTool(s, tool("marbella_tramite", "Ficha de un trámite de la sede electrónica de Marbella: descripción, requisitos, plazos, efecto del silencio, documentación que hay que aportar y normativa."),
		func(_ context.Context, _ *mcp.CallToolRequest, in tramiteIn) (*mcp.CallToolResult, *Tramite, error) {
			t, err := tramite(in.ID)
			return nil, t, err
		})

	mcp.AddTool(s, tool("marbella_cita_centros", "Oficinas municipales de Marbella que atienden con cita previa."),
		func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, centrosOut, error) {
			cs, _, err := citaCentros()
			return nil, centrosOut{cs}, err
		})

	mcp.AddTool(s, tool("marbella_cita_servicios", "Servicios con cita previa de una oficina municipal de Marbella."),
		func(_ context.Context, _ *mcp.CallToolRequest, in centroIn) (*mcp.CallToolResult, serviciosOut, error) {
			ss, err := citaServicios(in.Centro)
			if ss == nil {
				ss = []Servicio{}
			}
			return nil, serviciosOut{ss}, err
		})

	mcp.AddTool(s, tool("marbella_cita_dias", "Días con citas libres para un servicio de cita previa de Marbella."),
		func(_ context.Context, _ *mcp.CallToolRequest, in servicioIn) (*mcp.CallToolResult, diasOut, error) {
			ds, err := citaDias(in.Servicio)
			if ds == nil {
				ds = []string{}
			}
			return nil, diasOut{ds}, err
		})

	mcp.AddTool(s, tool("marbella_cita_horas", "Horas libres de un día para un servicio de cita previa de Marbella. Solo consulta: la reserva la hace la persona en la web, con su nombre y DNI."),
		func(_ context.Context, _ *mcp.CallToolRequest, in horasIn) (*mcp.CallToolResult, horasOut, error) {
			hs, err := citaHoras(in.Centro, in.Servicio, in.Fecha)
			if hs == nil {
				hs = []Hueco{}
			}
			return nil, horasOut{hs, citaForm()}, err
		})

	return s.Run(context.Background(), &mcp.StdioTransport{})
}
