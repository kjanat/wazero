//go:build linker

package linker_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeConfigEngineLinkage(t *testing.T) {
	const (
		compiler    = "github.com/kjanat/wazero/internal/engine/wazevo.NewEngine"
		interpreter = "github.com/kjanat/wazero/internal/engine/interpreter.NewEngine"
		source      = `package main

import (
	"context"

	"github.com/kjanat/wazero"
)

func main() {
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.CONSTRUCTOR())
	if _, err := r.Instantiate(ctx, []byte{0, 'a', 's', 'm', 1, 0, 0, 0}); err != nil {
		panic(err)
	}
	if err := r.Close(ctx); err != nil {
		panic(err)
	}
}
`
	)
	for _, tc := range []struct {
		constructor           string
		compiler, interpreter bool
	}{
		{"NewRuntimeConfigCompiler", true, false},
		{"NewRuntimeConfigInterpreter", false, true},
		{"NewRuntimeConfig", true, true},
	} {
		t.Run(tc.constructor, func(t *testing.T) {
			dir := t.TempDir()
			main := filepath.Join(dir, "main.go")
			binary := filepath.Join(dir, "embedder")
			if err := os.WriteFile(main, []byte(strings.Replace(source, "CONSTRUCTOR", tc.constructor, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
			build := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-o", binary, main)
			build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0", "GOFLAGS=")
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, output)
			}
			nm := exec.CommandContext(t.Context(), "go", "tool", "nm", binary)
			output, err := nm.CombinedOutput()
			if err != nil {
				t.Fatalf("go tool nm: %v\n%s", err, output)
			}
			symbols := make(map[string]bool)
			for line := range strings.SplitSeq(string(output), "\n") {
				fields := strings.Fields(line)
				if len(fields) == 3 {
					symbols[fields[2]] = true
				}
			}
			for _, want := range []struct {
				symbol string
				linked bool
			}{{compiler, tc.compiler}, {interpreter, tc.interpreter}} {
				if got := symbols[want.symbol]; got != want.linked {
					t.Errorf("%s linked = %t, want %t", want.symbol, got, want.linked)
				}
			}
		})
	}
}
