package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/swiftly-headquarters/kura/templates"
)

var kumiko = []string{"@kumiko/button", "@kumiko/card", "@kumiko/input"}

var validName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

const usage = `Usage:
  kura new <template> [flags] <dir>   create an app
  kura dev [-addr :8080]              run Vite and the server (dev proxy) from the app root
  kura build [railpack flags]         build the app image with Railpack from the app root

Templates:
  web   Go server (minato, gRPC + gRPC-web) and React web app (Vite, Kumiko),
        built into one binary with Railpack.

Flags of new:
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "dev":
		err = dev(os.Args[2:])
	case "build":
		err = build(os.Args[2:])
	case "new":
		if len(os.Args) < 3 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(2)
		}
		newApp()
		return
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "kura:", err)
		os.Exit(1)
	}
}

func newApp() {
	kind := os.Args[2]
	fs := flag.NewFlagSet("kura new "+kind, flag.ExitOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage); fs.PrintDefaults() }
	module := fs.String("module", "", "Go module path of the server (default: the app name)")
	fs.Parse(os.Args[3:])
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	if err := run(kind, fs.Arg(0), *module); err != nil {
		fmt.Fprintln(os.Stderr, "kura:", err)
		os.Exit(1)
	}
}

func run(kind, dir, module string) error {
	name := filepath.Base(dir)
	if !validName.MatchString(name) {
		return fmt.Errorf("app name %q: use lowercase letters, digits and dashes, starting with a letter", name)
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s already exists and is not empty", dir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if module == "" {
		module = name
	}
	data := templates.Data{Name: name, Module: module, Package: strings.ReplaceAll(name, "-", "_")}
	if err := templates.Render(kind, dir, data); err != nil {
		return err
	}
	server, web := filepath.Join(dir, "server"), filepath.Join(dir, "web")
	steps := []struct {
		dir  string
		name string
		args []string
	}{
		{server, "go", []string{"mod", "tidy"}},
		{web, "npm", []string{"install", "--no-audit", "--no-fund"}},
		{web, "npx", append([]string{"--yes", "shadcn@latest", "add", "--yes"}, kumiko...)},
		{web, "npm", []string{"run", "sdk"}},
	}
	for _, s := range steps {
		fmt.Printf("> %s %s\n", s.name, strings.Join(s.args, " "))
		cmd := exec.Command(s.name, s.args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = s.dir, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s %s in %s: %w", s.name, strings.Join(s.args, " "), s.dir, err)
		}
	}
	fmt.Printf("\nCreated %s. Next:\n  cd %s/web && npm run dev\n  cd %s/server && go run . -dev   # then open http://localhost:8080\n", dir, dir, dir)
	return nil
}
