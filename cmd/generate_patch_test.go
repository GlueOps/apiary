package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The committed SDK must carry the patch, and the patch must apply to what the
// generator emits — otherwise the next `generate sdk` silently brings back
// `%!s(*string=0x...)` in every agent error.
func TestPatchGoClientErrorsReplacesTheGeneratedFormatter(t *testing.T) {
	dir := t.TempDir()
	src := "package apiary\n\n" + generatedErrorFormatter + "\n"
	if err := os.WriteFile(filepath.Join(dir, "client.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := patchGoClientErrors(dir); err != nil {
		t.Fatalf("patch: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "client.go"))
	if strings.Contains(string(got), `fmt.Sprintf("%s (%s)"`) || !strings.Contains(string(got), "func errorModelField(") {
		t.Fatalf("the generated formatter survived:\n%s", got)
	}
	// Idempotent: a second pass must not duplicate the helper.
	if err := patchGoClientErrors(dir); err != nil {
		t.Fatal(err)
	}
	again, _ := os.ReadFile(filepath.Join(dir, "client.go"))
	if !bytes.Equal(again, got) {
		t.Fatal("a second patch changed the file")
	}

	committed, err := os.ReadFile(filepath.Join("..", "sdk", "go", "client.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(committed), readableErrorFormatter) {
		t.Fatal("sdk/go/client.go does not carry the readable error formatter; run `go run . generate sdk`")
	}
}
