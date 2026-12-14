// Command osneutral reports tracked Go files that build differently on linux/amd64, darwin/arm64 and windows/amd64.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/build"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the git ls-files call.
const gitTimeout = 30 * time.Second

// maxFiles bounds the tracked Go files one run checks; the repository holds about 740.
const maxFiles = 20000

// platform is one GOOS/GOARCH pair and the build context that reads files for it.
type platform struct {
	name string
	ctx  build.Context
}

// target is one CI runner platform and the architecture feature tags its default feature level sets.
type target struct {
	goos, goarch string
	features     []string
}

// targets returns the CI runner platforms; lint runs on the first one only (.github/workflows/ci.yml).
// Why: the feature tags are the defaults GOAMD64=v1 and GOARM64=v8.0 (internal/buildcfg gogoarchTags), which the runners keep.
func targets() []target {
	return []target{
		{goos: "linux", goarch: "amd64", features: []string{"amd64.v1"}},
		{goos: "darwin", goarch: "arm64", features: []string{"arm64.v8.0"}},
		{goos: "windows", goarch: "amd64", features: []string{"amd64.v1"}},
	}
}

// main runs osneutral on the command-line arguments and exits 1 on any finding or error.
func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "osneutral: ", 0).Fatal(err)
	}
}

// run opens -root DIR, checks every Go file git tracks under it, and returns an error when one builds differently across targets.
func run(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: osneutral -root DIR")
	}
	files, err := trackedGoFiles(ctx, args[1])
	if err != nil {
		return err
	}
	// Why: os.Root keeps every read inside DIR, symlinks included (gosec G304).
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return fmt.Errorf("open %s: %w", args[1], err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", args[1], closeErr)
		}
	}()
	return check([][]platform{platforms(root, false), platforms(root, true)}, files, out)
}

// trackedGoFiles lists the Go files git tracks under dir, slash-separated and relative to dir.
func trackedGoFiles(ctx context.Context, dir string) ([]string, error) {
	body, err := gitout.Output(ctx, dir, gitTimeout, "ls-files", "-z", "--", "*.go")
	if err != nil {
		return nil, fmt.Errorf("list Go files in %s: %w", dir, err)
	}
	body = strings.TrimSuffix(body, "\x00")
	if body == "" {
		return nil, fmt.Errorf("no tracked Go files under %s", dir)
	}
	files := strings.Split(body, "\x00")
	if len(files) > maxFiles {
		return nil, fmt.Errorf("%d tracked Go files under %s, more than %d", len(files), dir, maxFiles)
	}
	return files, nil
}

// platforms returns one build context per target with cgo set to cgo, each reading files through root.
func platforms(root *os.Root, cgo bool) []platform {
	list := targets()
	out := make([]platform, 0, len(list))
	for _, t := range list {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = t.goos, t.goarch
		ctx.ToolTags = toolTags(build.Default.ToolTags, build.Default.GOARCH, t.features)
		ctx.CgoEnabled = cgo
		ctx.JoinPath = path.Join
		ctx.OpenFile = func(name string) (io.ReadCloser, error) { return root.Open(name) }
		out = append(out, platform{name: t.goos + "/" + t.goarch, ctx: ctx})
	}
	return out
}

// toolTags returns host with the host architecture's feature tags replaced by features; other tags, such as goexperiment ones, stay.
func toolTags(host []string, hostArch string, features []string) []string {
	out := make([]string, 0, len(host)+len(features))
	for _, tag := range host {
		if !strings.HasPrefix(tag, hostArch+".") {
			out = append(out, tag)
		}
	}
	return append(out, features...)
}

// check writes one line per file whose build result differs across the platforms of one set, cgo off first, and returns an error when it found any.
func check(sets [][]platform, files []string, out io.Writer) error {
	var findings int
	for _, file := range files {
		line, err := differs(sets, file)
		if err != nil {
			return err
		}
		if line == "" {
			continue
		}
		findings++
		if _, err := fmt.Fprintf(out, "%s: %s; lint runs on Linux only (.github/workflows/ci.yml), so keep Go files OS- and architecture-neutral\n", file, line); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	if findings > 0 {
		return fmt.Errorf("%d file(s) build differently across %s", findings, names(sets[0]))
	}
	if _, err := fmt.Fprintf(out, "osneutral: %d Go file(s) build the same on %s, cgo off and on\n", len(files), names(sets[0])); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// differs describes the first set in sets whose platforms disagree on file, or returns "" when every set agrees.
func differs(sets [][]platform, file string) (string, error) {
	for _, set := range sets {
		on, off, err := split(set, file)
		if err != nil {
			return "", err
		}
		if len(on) > 0 && len(off) > 0 {
			cgo := "off"
			if set[0].ctx.CgoEnabled {
				cgo = "on"
			}
			return fmt.Sprintf("builds on %s but not on %s (cgo %s)", strings.Join(on, ", "), strings.Join(off, ", "), cgo), nil
		}
	}
	return "", nil
}

// split returns the platforms whose build includes file and those whose build leaves it out.
func split(platforms []platform, file string) (on, off []string, err error) {
	for i := range platforms {
		match, err := platforms[i].ctx.MatchFile(path.Dir(file), path.Base(file))
		if err != nil {
			return nil, nil, fmt.Errorf("match %s on %s: %w", file, platforms[i].name, err)
		}
		if match {
			on = append(on, platforms[i].name)
		} else {
			off = append(off, platforms[i].name)
		}
	}
	return on, off, nil
}

// names returns the platform names as a comma-separated list.
func names(platforms []platform) string {
	list := make([]string, 0, len(platforms))
	for _, p := range platforms {
		list = append(list, p.name)
	}
	return strings.Join(list, ", ")
}
