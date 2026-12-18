package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIHeaderKeygenSignVerifyPack(t *testing.T) {
	tmp := t.TempDir()
	headerPath := filepath.Join(tmp, "nsgo_nativeext.h")
	var out, errBuf bytes.Buffer
	if err := run([]string{"header", "-out", headerPath}, &out, &errBuf); err != nil {
		t.Fatalf("header: %v", err)
	}
	hdrBytes, err := os.ReadFile(headerPath)
	if err != nil || !strings.Contains(string(hdrBytes), "nsgo_nativeext_entry_v1") {
		t.Fatalf("invalid header written: %v", err)
	}

	keyPath := filepath.Join(tmp, "pub.key")
	out.Reset()
	if err := run([]string{"keygen", "-out", keyPath}, &out, &errBuf); err != nil {
		t.Fatalf("keygen: %v", err)
	}
	pubBytes, err := os.ReadFile(keyPath + ".pub")
	if err != nil {
		t.Fatalf("read pub key: %v", err)
	}

	stage := filepath.Join(tmp, "stage")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "nativeidea-plugin.yaml"), []byte("schema_version: 1\nid: acme.cli\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if err := run([]string{"sign", "-dir", stage, "-id", "acme.cli", "-version", "0.1.0", "-target", "universal", "-key-id", "k1", "-priv", keyPath}, &out, &errBuf); err != nil {
		t.Fatalf("sign: %v", err)
	}

	out.Reset()
	if err := run([]string{"verify", "-dir", stage, "-pub", strings.TrimSpace(string(pubBytes))}, &out, &errBuf); err != nil {
		t.Fatalf("verify: %v", err)
	}

	pkgPath := filepath.Join(tmp, "acme.cli-0.1.0-universal.niplugin")
	out.Reset()
	if err := run([]string{"pack", "-dir", stage, "-out", pkgPath}, &out, &errBuf); err != nil {
		t.Fatalf("pack: %v", err)
	}
	if !strings.Contains(out.String(), "sha256=") {
		t.Fatalf("expected sha256 output, got %q", out.String())
	}
	if st, err := os.Stat(pkgPath); err != nil || st.Size() == 0 {
		t.Fatalf("packed archive missing: %v", err)
	}
}
