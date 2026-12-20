# cmdbook

[![CI](https://github.com/whaixiao/cmdbook/actions/workflows/ci.yml/badge.svg)](https://github.com/whaixiao/cmdbook/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/whaixiao/cmdbook)](https://github.com/whaixiao/cmdbook/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

**Tu agenda de comandos, en la terminal.** Busca al instante ese comando de git, docker, linux, sql, mongodb, react, typescript, java, spring boot, python, kubectl o npm que nunca recuerdas, cópialo al portapapeles y sigue trabajando. Funciona sin conexión, es un solo binario y aprende de lo que más usas.

```console
$ cmdbook git deshacer
 1   git rebase --abort            Cancelar el rebase y volver al estado anterior                [git]
 2   git reset --soft HEAD~1       Deshacer el último commit manteniendo los cambios preparados  [git]
 3 ⚠ git reset --hard HEAD~1       Borrar el último commit y sus cambios                         [git]
 4   git restore --staged archivo  Sacar un archivo del área de preparación sin perder cambios   [git]

Nº para copiar (Enter para salir): 2
✓ Copiado: git reset --soft HEAD~1
```

🌐 **Versión web:** [whaixiao.github.io/cmdbook](https://whaixiao.github.io/cmdbook/)

![Versión web de cmdbook](docs/web.png)

## Por qué no es otra web de cheatsheets

| | cmdbook |
|---|---|
| ⚡ **Terminal primero** | `cmdbook docker logs` y lo tienes copiado, sin abrir el navegador. |
| 🔌 **Offline** | El catálogo va dentro del binario. |
| 🔎 **Búsqueda difusa** | Busca por tecnología, etiqueta o descripción, y tolera erratas (`rebse` → `git rebase`). |
| ★ **Tus comandos** | Guarda los que te cuestan, con notas y ejemplos. Aparecen primero. |
| 📈 **Ranking por uso** | Lo que más copias sube arriba. |
| ⚠ **Aviso de peligro** | `rm -rf`, `DROP`, `git push --force`, `reset --hard`… se marcan y piden confirmación antes de copiarse. |
| 🤝 **Contenido abierto** | Los comandos son archivos YAML en este repo: cualquiera puede añadir más con un pull request. |

## Instalación

**Binario** (Windows, macOS, Linux; amd64 y arm64): descárgalo de [Releases](https://github.com/whaixiao/cmdbook/releases/latest), descomprímelo y ponlo en tu `PATH`.

**Con Go** (1.22+):

```sh
go install github.com/whaixiao/cmdbook@latest
```

Consejo: crea un alias corto, por ejemplo `alias cb=cmdbook` (bash/zsh) o `Set-Alias cb cmdbook` (PowerShell).

## Uso

```sh
cmdbook git rebase              # busca y elige qué copiar
cmdbook -p 1 docker logs        # copia el primer resultado directamente
cmdbook -n 20 borrar            # muestra hasta 20 resultados
cmdbook -y -p 1 reset hard      # sin confirmación para comandos peligrosos

# Guarda tus propios comandos
cmdbook add -tech git -desc "Limpiar ramas remotas borradas" \
  -tags ramas,limpiar -note "lo uso los lunes" "git fetch --prune"

cmdbook update                  # descarga los comandos nuevos sin reinstalar
cmdbook export                  # imprime el catálogo en JSON
```

Los flags van antes de la búsqueda. Tus comandos y el historial de uso se guardan en la carpeta de configuración del usuario (`~/.config/cmdbook` en Linux, `%AppData%\cmdbook` en Windows, `~/Library/Application Support/cmdbook` en macOS). `mine.yaml` es un YAML normal: puedes editarlo a mano.

## Cómo funciona

```
commands/*.yaml ──go:embed──▶ binario cmdbook ──▶ búsqueda local + portapapeles
        │                                ▲
        └──cmdbook export──▶ commands.json ──▶ web estática (GitHub Pages)
                                         └──── cmdbook update
```

- **Un solo origen de datos:** los YAML de `commands/`. El binario los incluye al compilar, la web se genera a partir de ellos en cada push a `main` y `cmdbook update` descarga ese mismo JSON.
- **Ranking:** cada término debe coincidir (nombre exacto de tecnología > inicio de palabra > subcadena > errata). Después suman el uso personal y que el comando sea tuyo.
- **Peligro:** un conjunto de patrones en [`search.go`](search.go) decide qué comandos son destructivos. La web recibe ese mismo resultado ya calculado.
- **Calidad:** CI pasa `gofmt`, `go vet` y los tests, que además validan todos los YAML. Un PR con un comando mal escrito o duplicado no pasa.

## Contribuir

¿Falta un comando? Añádelo al YAML de su tecnología y abre un PR. Lo explica [CONTRIBUTING.md](CONTRIBUTING.md).

## Licencia

[MIT](LICENSE)
