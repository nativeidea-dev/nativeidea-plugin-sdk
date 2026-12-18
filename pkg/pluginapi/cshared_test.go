package pluginapi_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi"
)

func TestGoCSharedTemplateCompiles(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("C compiler required for Go -buildmode=c-shared")
	}

	ext := "so"
	target := runtime.GOOS + "_" + runtime.GOARCH
	switch runtime.GOOS {
	case "darwin":
		ext = "dylib"
		target = "macos_" + runtime.GOARCH
	case "windows":
		ext = "dll"
	}

	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	goMod := "module example.com/testplugin\n\ngo 1.24\n\nrequire github.com/nativeidea-dev/nativeidea-plugin-sdk v0.0.0\n\nreplace github.com/nativeidea-dev/nativeidea-plugin-sdk => " + repoRoot + "\n"
	if err := os.WriteFile(filepath.Join(stage, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "nsgo_nativeext.h"), []byte(pluginapi.CHeader()), 0o600); err != nil {
		t.Fatal(err)
	}

	libRel := "lib/libhello." + ext
	spec := pluginapi.PluginTemplateSpec{
		ID:          "acme.gohello",
		Name:        "Go Hello",
		Publisher:   "acme",
		Version:     "0.1.0",
		Description: "Compiled Go c-shared nativeext plugin",
		Target:      target,
		LibRelPath:  libRel,
		Format:      ext,
	}
	if err := os.WriteFile(filepath.Join(stage, "main.go"), []byte(pluginapi.RenderGoCSharedSource(spec)), 0o600); err != nil {
		t.Fatal(err)
	}
	libAbs := filepath.Join(stage, filepath.FromSlash(libRel))
	if err := os.MkdirAll(filepath.Dir(libAbs), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", libAbs, ".")
	cmd.Dir = stage
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build -buildmode=c-shared failed: %v\n%s", err, out)
	}
	info, err := os.Stat(libAbs)
	if err != nil || info.Size() == 0 {
		t.Fatalf("expected compiled shared library at %s, stat err=%v", libAbs, err)
	}
}
