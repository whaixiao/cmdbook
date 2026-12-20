# Contribuir a cmdbook

La forma más útil de ayudar es añadir comandos.

## Añadir un comando

1. Abre el archivo de la tecnología en [`commands/`](commands/) (por ejemplo `commands/git.yaml`). Si la tecnología no existe aún, crea `commands/<tecnologia>.yaml`.
2. Añade una entrada:

   ```yaml
   tech: git
   commands:
     - cmd: git log -p -- archivo
       desc: Ver el historial de cambios de un archivo con sus diffs
       tags: [historial, archivo]
       note: Opcional, un matiz útil
       example: Opcional, un ejemplo concreto
   ```

   - `cmd` y `desc` son obligatorios. Escribe la descripción pensando en cómo lo buscaría alguien («deshacer», «borrar», «ver logs»…).
   - Usa `<marcadores>` para los valores que hay que sustituir.
   - Si el comando contiene `: ` o empieza por un carácter especial de YAML, escríbelo con `cmd: >-` y el comando en la línea siguiente (mira el `curl` de `linux.yaml`).
   - No hace falta marcar los comandos peligrosos: se detectan solos. Si encuentras uno que no se detecta, añade el patrón en `search.go` y un caso en `TestIsDangerous`.
3. Comprueba que todo es válido:

   ```sh
   go test ./...
   ```

4. Abre un pull request. Cuando se fusione, la web se actualiza sola y los usuarios lo reciben con `cmdbook update`.

## Desarrollo

```sh
go run . git rebase                         # probar la búsqueda
go run . export > web/commands.json         # generar los datos de la web
npx serve web                               # ver la web en local
```

Las versiones se publican creando una etiqueta `vX.Y.Z`. GoReleaser compila los binarios y crea la release.
