package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func inApp() error {
	for _, d := range []string{"server", "web"} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			return fmt.Errorf("run this from the app root (the folder with server/ and web/)")
		}
	}
	return nil
}

type proc struct {
	cmd  *exec.Cmd
	done chan error
}

func startProc(ctx context.Context, dir, exe string, args ...string) (*proc, error) {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &proc{cmd, make(chan error, 1)}
	go func() { p.done <- cmd.Wait() }()
	return p, nil
}

func (p *proc) stop() {
	if p != nil {
		p.cmd.Process.Kill()
		<-p.done
	}
}

func dev(args []string) error {
	fs := flag.NewFlagSet("kura dev", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "server listen address")
	fs.Parse(args)
	if err := inApp(); err != nil {
		return err
	}
	vitejs := filepath.Join("node_modules", "vite", "bin", "vite.js")
	if _, err := os.Stat(filepath.Join("web", vitejs)); err != nil {
		return errors.New("web/node_modules is missing: run `npm install` in web")
	}
	tmp, err := os.MkdirTemp("", "kura-dev-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	vite, err := startProc(ctx, "web", "node", vitejs)
	if err != nil {
		return fmt.Errorf("vite: %w", err)
	}
	changed := make(chan struct{}, 1)
	go watch(ctx, "server", changed)

	var srv *proc
	builds := 0
	rebuild := func() {
		builds++
		bin := filepath.Join(tmp, fmt.Sprintf("server%d", builds))
		if runtime.GOOS == "windows" {
			bin += ".exe"
		}
		if err := runIn("server", "go", "build", "-o", bin, "."); err != nil {
			fmt.Fprintln(os.Stderr, "kura dev: build failed; the previous server keeps running. Waiting for changes.")
			return
		}
		srv.stop()
		srv = nil
		p, err := startProc(ctx, "server", bin, "-dev", "-addr", *addr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "kura dev: server:", err)
			return
		}
		srv = p
		syncSDK(bin)
	}
	rebuild()
	fmt.Printf("\nkura dev: open http://localhost%s (not :5173). Edits in server/ rebuild it and refresh the SDK. Ctrl-C stops.\n\n", portOf(*addr))

	for {
		var srvExit <-chan error
		if srv != nil {
			srvExit = srv.done
		}
		select {
		case <-ctx.Done():
			vite.stop()
			srv.stop()
			return nil
		case err := <-vite.done:
			srv.stop()
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("vite exited: %v", err)
		case err := <-srvExit:
			srv = nil
			fmt.Fprintf(os.Stderr, "kura dev: server exited (%v). Waiting for changes.\n", err)
		case <-changed:
			time.Sleep(300 * time.Millisecond)
			select {
			case <-changed:
			default:
			}
			rebuild()
		}
	}
}

func syncSDK(bin string) {
	next := bin + ".proto"
	if err := runIn("server", bin, "-proto", next); err != nil {
		return
	}
	a, _ := os.ReadFile(next)
	b, _ := os.ReadFile(filepath.Join("server", "api.proto"))
	if bytes.Equal(a, b) {
		return
	}
	fmt.Println("kura dev: the API changed, regenerating api.proto and the SDK")
	if err := runIn("web", "npm", "run", "sdk"); err != nil {
		fmt.Fprintln(os.Stderr, "kura dev: SDK generation failed; fix it and save again.")
	}
}

func watch(ctx context.Context, dir string, changed chan<- struct{}) {
	last := signature(dir)
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if s := signature(dir); s != last {
				last = s
				select {
				case changed <- struct{}{}:
				default:
				}
			}
		}
	}
}

func signature(dir string) uint64 {
	h := fnv.New64a()
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		n := d.Name()
		if d.IsDir() {
			if n == "dist" || n == "node_modules" || strings.HasPrefix(n, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(n, ".go") || n == "go.mod" || n == "go.sum" {
			if fi, err := d.Info(); err == nil {
				fmt.Fprintf(h, "%s %d %d\n", p, fi.ModTime().UnixNano(), fi.Size())
			}
		}
		return nil
	})
	return h.Sum64()
}

func portOf(addr string) string {
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		return addr[i:]
	}
	return ":" + addr
}

func build(args []string) error {
	if err := inApp(); err != nil {
		return err
	}
	if _, err := exec.LookPath("railpack"); err != nil {
		return errors.New("railpack is not on PATH: see https://railpack.com/installation")
	}
	return runIn(".", "railpack", append([]string{"build", "."}, args...)...)
}

func runIn(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Stdin = dir, os.Stdout, os.Stderr, os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %v: %w", name, args, err)
	}
	return nil
}
