# marbella-cli

El Ayuntamiento de Marbella desde la terminal o desde tu agente: una CLI con
servidor MCP que consulta lo que el Ayuntamiento publica sin identificarse.

No es oficial. Solo lee páginas públicas y no guarda nada.

## Instalar

Descarga el binario de tu sistema (macOS, Linux o Windows) desde
[Releases](https://github.com/wiyarmir/marbella-cli/releases), o con Go:

```sh
go install github.com/wiyarmir/marbella-cli/cmd/marbella@latest
```

## Uso

```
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
```

Opciones, en cualquier posición:

| Opción | Qué hace |
|---|---|
| `-q`, `--buscar TEXTO` | solo las entradas que contienen esas palabras (sin distinguir mayúsculas ni tildes) |
| `-n`, `--limite N` | como mucho N entradas |
| `-p`, `--pagina N` | página N de un listado de sección |
| `--json` | salida en JSON |
| `-h`, `--help` | ayuda |
| `--version` | versión |

Los datos salen por la salida estándar y los errores por la de error. Estado de
salida: `0` bien, `1` falló una fuente, `2` orden mal escrita.

```sh
marbella empleo -q bombero
marbella empleo ver 5111            # bases, edictos y listas, con enlace a cada PDF
marbella ordenanzas -q playas
marbella tramites -q padrón
marbella tramites ver d120f65c-c936-4a95-bd50-e7ae970ca149   # alta en el padrón
marbella cita servicios 1002        # Plaza de los Naranjos
marbella cita dias 347
marbella cita horas 1002 347 2027-01-05
```

## Servidor MCP

```sh
claude mcp add marbella -- /ruta/a/marbella mcp
```

Herramientas, todas de solo lectura: `marbella_noticias`, `marbella_agenda`,
`marbella_listado`, `marbella_ficha`, `marbella_tramites`, `marbella_tramite`,
`marbella_cita_centros`, `marbella_cita_servicios`, `marbella_cita_dias`,
`marbella_cita_horas`.

Los listados devuelven como mucho 50 entradas por llamada, con el total y un
aviso cuando hay más; `buscar` y `limite` lo ajustan.

## Fuentes

| Comando | Fuente |
|---|---|
| `noticias` | RSS de `www.marbella.es/actualidad/noticias.html` (las ocho más recientes) |
| `agenda` | `www.marbella.es/agenda.html` |
| `empleo`, `subvenciones`, `comunicados`, `ordenanzas`, `fiscales`, `reglamentos` | `ayuntamiento.marbella.es`, listado y ficha de cada sección |
| `tramites` | catálogo de `marbella.sedelectronica.es` |
| `cita` | `citaprevia.marbella.es` |

## Límites

- **Trámites.** El `robots.txt` de la sede electrónica solo permite su portada.
  `tramites` la consulta igualmente, a petición de una persona: el catálogo es
  una página y cada trámite otra. No recorre el tablón de anuncios de la sede.
- **Cita previa.** Solo consulta. La reserva pide nombre y DNI y se hace en la web.
- **Empleo.** Las subcategorías que cuelgan del listado (estabilización, procesos
  de años anteriores) no se recorren.
- **Fechas.** Se devuelven como las escribe la fuente («09 Marzo 2026»), salvo
  las de noticias y cita previa, que van en formato ISO.

## Desarrollo

```sh
go build -o bin/marbella ./cmd/marbella
go test ./...
```

Una etiqueta `vX.Y.Z` publica la versión con sus binarios.

Las pruebas usan páginas y respuestas reales capturadas en `testdata/`.

Inspirado en [alicante-cli](https://github.com/aam9063/alicante-cli).
