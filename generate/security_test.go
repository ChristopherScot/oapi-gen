package generate

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ChristopherScot/oapi-gen/codegen"
)

// A spec that declares securitySchemes changes ogen's NewClient
// signature, and the wrapper we generate has to match it. Generate from
// one and compile the result: reading the schemes has to work, and the
// security-aware wrapper has to build against what ogen produced.
func TestGeneratesFromASpecWithSecuritySchemes(t *testing.T) {
	if testing.Short() {
		t.Skip("generates and compiles a Go client")
	}
	dir := t.TempDir()
	spec, err := os.ReadFile(filepath.Join("testdata", "security.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string][]byte{
		"openapi.yml": spec,
		"go.mod":      []byte("module securityprobe\n\ngo 1.27\n\nrequire github.com/ogen-go/ogen " + codegen.OgenVersion + "\n"),
	} {
		if err := os.WriteFile(filepath.Join(dir, path), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "api"), 0o755); err != nil {
		t.Fatal(err)
	}

	g := Generator{Log: io.Discard}
	if err := g.Self(dir, "openapi.yml", SelfOptions{GoOut: "api", Package: "api"}); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"mod", "tidy"}, {"vet", "./api"}} {
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, output)
		}
	}
}
