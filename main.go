// Command cmdbook is a fast, offline command cheatsheet for the terminal.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

var version = "dev"

const catalogURL = "https://whaixiao.github.io/cmdbook/commands.json"

const usageText = `cmdbook — tu agenda de comandos en la terminal

Uso:
  cmdbook [-n 10] [-p N] [-y] <búsqueda...>   busca y copia un comando
  cmdbook add -tech git -desc "..." [-tags a,b] [-note ...] [-example ...] "<comando>"
  cmdbook update                             descarga el catálogo más reciente
  cmdbook export                             imprime el catálogo en JSON
  cmdbook version

Ejemplos:
  cmdbook git rebase
  cmdbook docker borrar
  cmdbook -p 1 git deshacer commit           copia el primer resultado sin preguntar
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "add":
			return cmdAdd(args[1:])
		case "update":
			return cmdUpdate()
		case "export":
			return cmdExport()
		case "version", "--version":
			fmt.Println("cmdbook", appVersion())
			return nil
		case "help", "-h", "--help":
			fmt.Print(usageText)
			return nil
		}
	}
	return cmdSearch(args)
}

func cmdSearch(args []string) error {
	fs := flag.NewFlagSet("cmdbook", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usageText) }
	limit := fs.Int("n", 10, "máximo de resultados")
	pick := fs.Int("p", 0, "copiar el resultado N sin preguntar")
	yes := fs.Bool("y", false, "no pedir confirmación en comandos peligrosos")
	if err := fs.Parse(args); err != nil {
		return err
	}
	all, err := loadAll()
	if err != nil {
		return err
	}
	res := search(all, strings.Join(fs.Args(), " "), loadUsage())
	if len(res) == 0 {
		fmt.Println("Sin resultados. Añade el tuyo con: cmdbook add")
		return nil
	}
	if len(res) > *limit {
		res = res[:*limit]
	}
	printResults(os.Stdout, res)

	in := bufio.NewReader(os.Stdin)
	n := *pick
	if n == 0 {
		if !isTerminal(os.Stdin) {
			return nil
		}
		fmt.Print("\nNº para copiar (Enter para salir): ")
		line, _ := in.ReadString('\n')
		if line = strings.TrimSpace(line); line == "" {
			return nil
		}
		if n, err = strconv.Atoi(line); err != nil {
			return fmt.Errorf("%q no es un número", line)
		}
	}
	if n < 1 || n > len(res) {
		return fmt.Errorf("elige un número entre 1 y %d", len(res))
	}
	c := res[n-1]
	if c.Danger && !*yes {
		fmt.Printf("⚠  Comando peligroso: %s\n¿Copiar igualmente? [s/N] ", c.Cmd)
		ans, _ := in.ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(ans)); a != "s" && a != "y" {
			fmt.Println("Cancelado.")
			return nil
		}
	}
	if err := copyToClipboard(c.Cmd); err != nil {
		fmt.Println(c.Cmd) // fall back to printing so the user can still copy it
		return fmt.Errorf("portapapeles: %w", err)
	}
	fmt.Println("✓ Copiado:", c.Cmd)
	if c.Example != "" {
		fmt.Println("  Ejemplo:", c.Example)
	}
	if c.Note != "" {
		fmt.Println("  Nota:", c.Note)
	}
	return bumpUsage(c)
}

func printResults(w io.Writer, res []Command) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for i, c := range res {
		mark := "  "
		if c.Danger {
			mark = "⚠ "
		}
		tech := c.Tech
		if c.Mine {
			tech += " ★"
		}
		fmt.Fprintf(tw, "%2d %s%s\t%s\t[%s]\n", i+1, mark, c.Cmd, c.Desc, tech)
	}
	tw.Flush()
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func cmdAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	tech := fs.String("tech", "", "tecnología (git, docker...)")
	desc := fs.String("desc", "", "qué hace")
	tags := fs.String("tags", "", "etiquetas separadas por comas")
	note := fs.String("note", "", "nota personal")
	example := fs.String("example", "", "ejemplo de uso")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c := Command{
		Tech:    strings.ToLower(strings.TrimSpace(*tech)),
		Cmd:     strings.TrimSpace(strings.Join(fs.Args(), " ")),
		Desc:    strings.TrimSpace(*desc),
		Note:    *note,
		Example: *example,
	}
	for _, t := range strings.Split(*tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			c.Tags = append(c.Tags, t)
		}
	}
	if c.Cmd == "" || c.Tech == "" || c.Desc == "" {
		return errors.New(`uso: cmdbook add -tech git -desc "qué hace" "<comando>"`)
	}
	mine, err := loadMine()
	if err != nil {
		return err
	}
	for i, m := range mine {
		if key(m) == key(c) {
			mine[i] = c // re-adding updates the entry
			return saveMine(mine)
		}
	}
	if err := saveMine(append(mine, c)); err != nil {
		return err
	}
	fmt.Println("✓ Guardado en", minePath())
	if isDangerous(c.Cmd) {
		fmt.Println("⚠  Marcado como peligroso: se pedirá confirmación al copiarlo.")
	}
	return nil
}

func cmdExport() error {
	cs, err := loadEmbedded()
	if err != nil {
		return err
	}
	for i := range cs {
		cs[i].Danger = isDangerous(cs[i].Cmd)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	return enc.Encode(cs)
}

func cmdUpdate() error {
	client := http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(catalogURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("descarga fallida: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	var cs []Command
	if err := json.Unmarshal(b, &cs); err != nil || len(cs) == 0 {
		return errors.New("el catálogo descargado no es válido; se mantiene el actual")
	}
	if err := writeFile(catalogPath(), b); err != nil {
		return err
	}
	fmt.Printf("✓ Catálogo actualizado: %d comandos\n", len(cs))
	return nil
}

// appVersion prefers the release ldflags value, then the module version `go install pkg@vX` records.
func appVersion() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return version
}
