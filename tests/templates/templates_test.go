package templates_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/swiftly-headquarters/kura/templates"
)

func TestRenderWeb(t *testing.T) {
	dir := t.TempDir()
	data := templates.Data{Name: "my-app", Module: "example.com/my-app", Package: "my_app"}
	if err := templates.Render("web", dir, data); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for name, want := range map[string]string{
		"server/go.mod":        "module example.com/my-app\n",
		"server/main.go":       `api.GRPCService = "my_app.v1.App"`,
		"web/package.json":     `"name": "my-app"`,
		"web/index.html":       "<title>my-app</title>",
		"go.work":              "use ./server",
		".gitignore":           "/server/dist/web/",
		"server/dist/.gitkeep": "",
		"railpack.json":        `"provider": "golang"`,
		"web/src/App.tsx":      `from "@/sdk"`,
	} {
		if got := read(name); !strings.Contains(got, want) {
			t.Errorf("%s: want %q in:\n%s", name, want, got)
		}
	}
	for _, name := range []string{"server/main.go.tmpl", "_gitignore", "server/dist/_gitkeep"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s should have been renamed", name)
		}
	}
}

func TestRenderedGoParses(t *testing.T) {
	dir := t.TempDir()
	if err := templates.Render("web", dir, templates.Data{Name: "my-app", Module: "example.com/my-app", Package: "my_app"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "server", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.go", b, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
}

func TestRenderUnknownTemplate(t *testing.T) {
	for _, kind := range []string{"nope", ".", ""} {
		if err := templates.Render(kind, t.TempDir(), templates.Data{}); err == nil {
			t.Errorf("%q: expected an error", kind)
		}
	}
}
