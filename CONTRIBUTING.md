# Contribuir

Hace falta Go (la versión de `go.mod`).

```sh
go build -o bin/marbella ./cmd/marbella
gofmt -l . && go vet ./... && go test ./...
```

Eso mismo es lo que comprueba la CI en cada pull request.

## Cuando una web municipal cambia

Los parsers se prueban contra páginas reales guardadas en
`cmd/marbella/testdata/`. Si un comando deja de devolver datos:

1. Descarga la página actual y sustituye la captura.
2. Ajusta el parser hasta que la prueba pase.
3. Comprueba el comando contra la web real.

## Añadir una fuente

- Solo páginas públicas, sin identificarse. Nada que escriba: ni reservas ni
  formularios.
- Una petición por consulta de la persona; sin recorridos en bloque.
- Una captura real en `testdata/` y una prueba que la lea.
- El comando, su herramienta MCP y su fila en el README, en el mismo cambio.
- Si la captura trae datos personales, quítalos antes de subirla.

## Versiones

Añade la versión a `CHANGELOG.md` y sube una etiqueta `vX.Y.Z`; el flujo
`release` compila y publica los binarios.

## Errores

Abre una incidencia con el comando que ejecutaste, lo que salió y lo que
esperabas.
