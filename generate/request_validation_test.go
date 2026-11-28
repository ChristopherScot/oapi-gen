package generate

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ChristopherScot/oapi-gen/codegen"
)

// Exercise the configs through the real generation entry points. A flag
// present in a string is not proof that ogen uses it before the transport.
func TestGeneratedGoRequestValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("generates and compiles Go clients")
	}
	for _, mode := range []string{"self", "third-party", "existing-config"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write := func(path string, body []byte) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, path), body, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			read := func(path string) []byte {
				t.Helper()
				body, err := os.ReadFile(filepath.Join("testdata", path))
				if err != nil {
					t.Fatal(err)
				}
				return body
			}
			write("openapi.yml", read("request-validation.yml"))
			write("go.mod", []byte("module validationprobe\n\ngo 1.27\n\nrequire github.com/ogen-go/ogen "+codegen.OgenVersion+"\n"))
			if err := os.Mkdir(filepath.Join(dir, "api"), 0o755); err != nil {
				t.Fatal(err)
			}
			const existingConfig = "generator:\n  features:\n    disable:\n      - 'ogen/otel'\n      - 'client/request/validation'\n"
			if mode == "existing-config" {
				write("api/ogen.yml", []byte(existingConfig))
			}
			g := Generator{Log: io.Discard}
			var err error
			if mode == "self" {
				err = g.Self(dir, "openapi.yml", SelfOptions{GoOut: "api", Package: "api"})
			} else {
				err = g.Generate(dir, "probe", Client{Spec: "openapi.yml", Out: "api"}, false)
			}
			if err != nil {
				t.Fatal(err)
			}
			if mode == "existing-config" {
				got, err := os.ReadFile(filepath.Join(dir, "api", "ogen.yml"))
				if err != nil || string(got) != existingConfig {
					t.Fatalf("author's config changed: %q, %v", got, err)
				}
			}
			write("api/validation_test.go", read("request-validation.go"))
			if mode == "existing-config" {
				write("api/expectation_test.go", []byte("package api\nconst wantValidation = false\n"))
			} else {
				write("api/expectation_test.go", []byte("package api\nconst wantValidation = true\n"))
			}
			for _, args := range [][]string{{"mod", "tidy"}, {"test", "-race", "-timeout=1m", "./api"}} {
				cmd := exec.CommandContext(t.Context(), "go", args...)
				cmd.Dir = dir
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %v: %v\n%s", args, err, output)
				}
			}
		})
	}
}
