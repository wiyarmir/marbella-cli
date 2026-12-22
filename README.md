# marbella-cli

Consulta el Ayuntamiento de Marbella desde la terminal o desde un agente (MCP).
No es oficial: lee las webs municipales públicas, sin identificarse.

```console
$ marbella tramites -q "alta padrón"
[d120f65c-c936-4a95-bd50-e7ae970ca149] Solicitud de Alta o Renovación de la Inscripción en el Padrón Municipal de Habitantes
  Presentación electrónica
  https://marbella.sedelectronica.es/catalog/t/d120f65c-c936-4a95-bd50-e7ae970ca149

$ marbella cita horas 1002 347 2027-01-05
10:45  (1 libres)
11:15  (3 libres)
```

## Instalar

Binarios para macOS, Linux y Windows en
[Releases](https://github.com/wiyarmir/marbella-cli/releases). Con Go:

```sh
go install github.com/wiyarmir/marbella-cli/cmd/marbella@latest
```

## Comandos

| Comando | Devuelve |
|---|---|
| `marbella noticias` | Las ocho noticias municipales más recientes |
| `marbella agenda` | Eventos destacados, en curso y próximos |
| `marbella empleo` | Convocatorias de empleo público |
| `marbella subvenciones` | Subvenciones y becas |
| `marbella comunicados` | Comunicados, bandos y anuncios |
| `marbella ordenanzas` · `fiscales` · `reglamentos` | Normativa municipal |
| `marbella <sección> ver ID` | Una entrada con sus fechas y cada PDF adjunto |
| `marbella tramites` | Los trámites de la sede electrónica |
| `marbella tramites ver ID` | Requisitos, plazos, documentación y normativa de un trámite |
| `marbella tablon` | Edictos y anuncios recientes del tablón de la sede |
| `marbella cita centros` | Oficinas con cita previa |
| `marbella cita servicios CENTRO` | Servicios de una oficina |
| `marbella cita dias SERVICIO` | Días con citas libres |
| `marbella cita horas CENTRO SERVICIO AAAA-MM-DD` | Horas libres de un día |
| `marbella mcp` | Servidor MCP por stdio |

Opciones, en cualquier posición:

| Opción | Efecto |
|---|---|
| `-q`, `--buscar TEXTO` | Solo las entradas con esas palabras, sin distinguir mayúsculas ni tildes |
| `-n`, `--limite N` | Como mucho N entradas |
| `-p`, `--pagina N` | Página N del listado de una sección |
| `--json` | Salida en JSON |

Estado de salida: `0` bien, `1` falló una fuente, `2` orden mal escrita.

Una vez al día consulta en GitHub si hay versión nueva y, si la hay, lo avisa en
una línea por la salida de error. Solo en una terminal: nunca en tuberías ni en
el servidor MCP. `MARBELLA_NO_UPDATE_CHECK=1` lo desactiva.

## MCP

Vale para cualquier cliente que lance un servidor por stdio:

```json
{ "mcpServers": { "marbella": { "command": "marbella", "args": ["mcp"] } } }
```

En Claude Code: `claude mcp add marbella -- marbella mcp`.

Once herramientas de solo lectura: `marbella_noticias`, `marbella_agenda`,
`marbella_listado`, `marbella_ficha`, `marbella_tramites`, `marbella_tramite`,
`marbella_tablon`,
`marbella_cita_centros`, `marbella_cita_servicios`, `marbella_cita_dias` y
`marbella_cita_horas`. Los listados devuelven 50 entradas por llamada, con el
total; `buscar` y `limite` lo ajustan.

## Fuentes

| Comando | Fuente |
|---|---|
| `noticias`, `agenda` | `www.marbella.es` |
| `empleo`, `subvenciones`, `comunicados`, `ordenanzas`, `fiscales`, `reglamentos` | `ayuntamiento.marbella.es` |
| `tramites`, `tablon` | `marbella.sedelectronica.es` |
| `cita` | `citaprevia.marbella.es` |

## Límites

- La cita previa solo se consulta. Reservar pide nombre y DNI y se hace en la web.
- Del tablón de anuncios solo llega la primera página, la más reciente.
- De empleo no se leen las subcategorías (estabilización, procesos antiguos).
- Las fechas van como las escribe la fuente («09 Marzo 2026»), salvo las de
  noticias y cita previa, en formato ISO.

## Créditos

La idea es de [alicante-cli](https://github.com/aam9063/alicante-cli).
Licencia [MIT](LICENSE). Cambios en [CHANGELOG.md](CHANGELOG.md); para
contribuir, [CONTRIBUTING.md](CONTRIBUTING.md).
