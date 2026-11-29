package templates

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed all:web
var files embed.FS

type Data struct {
	Name    string
	Module  string
	Package string
}

func Render(kind, dir string, data Data) error {
	if _, err := fs.Stat(files, kind); err != nil || kind == "." {
		return fmt.Errorf("unknown template %q", kind)
	}
	root, _ := fs.Sub(files, kind)
	return fs.WalkDir(root, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		if n, ok := strings.CutSuffix(name, ".tmpl"); ok {
			t, err := template.New(name).Option("missingkey=error").Parse(string(b))
			if err != nil {
				return err
			}
			var out bytes.Buffer
			if err := t.Execute(&out, data); err != nil {
				return err
			}
			name, b = n, out.Bytes()
		}
		parent, base := path.Split(name)
		if rest, ok := strings.CutPrefix(base, "_"); ok {
			base = "." + rest
		}
		dest := filepath.Join(dir, filepath.FromSlash(parent+base))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, b, 0o644)
	})
}
