package pluginapi

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type stubCaller struct {
	lastService string
	lastMethod  string
	lastPayload []byte
	lastCB      CallbackHandler
	resp        []byte
	handle      Handle
}

func (s *stubCaller) InvokeHost(service, method string, payload []byte, cb CallbackHandler) (Handle, []byte, error) {
	s.lastService = service
	s.lastMethod = method
	s.lastPayload = append([]byte(nil), payload...)
	s.lastCB = cb
	return s.handle, s.resp, nil
}

func TestClientTypedRequestsAndCallbacks(t *testing.T) {
	caller := &stubCaller{handle: 42}
	client := NewClient(caller)

	h, err := client.RegisterAction(RegisterActionRequest{
		ID:       "acme.demo.run",
		Title:    "Run Demo",
		Shortcut: "ctrl+alt+shift+p",
	}, func(ev ActionInvokeEvent) (ActionInvokeResult, error) {
		return ActionInvokeResult{OK: true, Message: "ran:" + ev.ActionID}, nil
	})
	if err != nil {
		t.Fatalf("RegisterAction: %v", err)
	}
	if h != 42 || caller.lastService != ServiceActions || caller.lastMethod != MethodActionRegister {
		t.Fatalf("unexpected call: h=%d svc=%q meth=%q", h, caller.lastService, caller.lastMethod)
	}
	if caller.lastCB == nil {
		t.Fatal("expected action callback")
	}
	in, _ := json.Marshal(ActionInvokeEvent{ActionID: "acme.demo.run"})
	out, err := caller.lastCB(in)
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	var res ActionInvokeResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if !res.OK || res.Message != "ran:acme.demo.run" {
		t.Fatalf("unexpected result: %+v", res)
	}

	caller.resp, _ = json.Marshal(GetSettingResponse{Found: true, Value: "hello"})
	got, err := client.GetSetting("greeting")
	if err != nil || !got.Found || got.Value != "hello" {
		t.Fatalf("GetSetting = %+v, err=%v", got, err)
	}
}

func TestSignAndVerifyDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nativeidea-plugin.yaml"), []byte("id: acme.demo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib", "plugin.bin"), []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	regPub, regPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	sig, err := SignDirectory(dir, "acme.demo", "1.0.0", "macos_arm64", "acme-key-1", priv, true)
	if err != nil {
		t.Fatalf("SignDirectory: %v", err)
	}
	if err := VerifyPublisherSignature(sig, pub); err != nil {
		t.Fatalf("VerifyPublisherSignature: %v", err)
	}
	if err := AddRegistrySignature(sig, "reg-1", regPriv); err != nil {
		t.Fatalf("AddRegistrySignature: %v", err)
	}
	if err := VerifyRegistrySignature(sig, regPub); err != nil {
		t.Fatalf("VerifyRegistrySignature: %v", err)
	}

	decodedPub, err := DecodePublicKey(sig.PublisherPublicKey)
	if err != nil {
		t.Fatalf("DecodePublicKey: %v", err)
	}
	if err := VerifyPublisherSignature(sig, decodedPub); err != nil {
		t.Fatalf("VerifyPublisherSignature with decoded key: %v", err)
	}

	// Tampering with version breaks verification.
	tampered := *sig
	tampered.Version = "1.0.1"
	if err := VerifyPublisherSignature(&tampered, pub); err == nil {
		t.Fatal("expected tampered version to fail verification")
	}

	// BuildPackageZIP produces a deterministic, valid ZIP archive.
	zipA, err := BuildPackageZIP(dir)
	if err != nil {
		t.Fatalf("BuildPackageZIP: %v", err)
	}
	zipB, err := BuildPackageZIP(dir)
	if err != nil {
		t.Fatalf("BuildPackageZIP second pass: %v", err)
	}
	if !bytes.Equal(zipA, zipB) {
		t.Fatal("BuildPackageZIP output is not deterministic")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipA), int64(len(zipA)))
	if err != nil {
		t.Fatalf("open generated zip: %v", err)
	}
	if len(zr.File) != 3 {
		t.Fatalf("zip entry count = %d, want 3", len(zr.File))
	}
}

func TestRenderTemplatesAndEmbeddedHeader(t *testing.T) {
	if hdr := CHeader(); !strings.Contains(hdr, "nsgo_nativeext_entry_v1") {
		t.Fatal("embedded nsgo_nativeext.h missing nsgo_nativeext_entry_v1")
	}

	spec := PluginTemplateSpec{
		ID:          "acme.hello",
		Name:        "Hello Plugin",
		Publisher:   "acme",
		Version:     "0.1.0",
		Description: "Sample Go plugin",
		Target:      "macos_arm64",
		LibRelPath:  "lib/libhello.dylib",
		Format:      "dylib",
		SHA256:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	pluginYAML := RenderPluginManifest(spec)
	if !strings.Contains(pluginYAML, "id: acme.hello") || !strings.Contains(pluginYAML, "onCommand:acme.hello.run") {
		t.Fatalf("unexpected plugin manifest:\n%s", pluginYAML)
	}
	extYAML := RenderNativeExtManifest(spec)
	if !strings.Contains(extYAML, "unload_policy: resident") || !strings.Contains(extYAML, "path: lib/libhello.dylib") {
		t.Fatalf("unexpected nativeext manifest:\n%s", extYAML)
	}
	src := RenderGoCSharedSource(spec)
	if !strings.Contains(src, "github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi") {
		t.Fatalf("Go c-shared template does not import github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi")
	}
}

func TestClientEditorServiceWrappers(t *testing.T) {
	caller := &stubCaller{handle: 99}
	client := NewClient(caller)

	h, err := client.RegisterKeyInterceptor(RegisterKeyInterceptorRequest{
		ID:               "nativeidea.vim.keys",
		CapturePrintable: true,
		InsertKeys:       []string{"escape", "ctrl+["},
	}, func(ev EditorKeyEvent) (EditorKeyResponse, error) {
		capFalse := false
		return EditorKeyResponse{Consumed: ev.Key == "i", CapturePrintable: &capFalse}, nil
	})
	if err != nil {
		t.Fatalf("RegisterKeyInterceptor: %v", err)
	}
	if h != 99 || caller.lastService != ServiceEditor || caller.lastMethod != MethodEditorRegisterKeyInterceptor {
		t.Fatalf("unexpected call: h=%d svc=%q meth=%q", h, caller.lastService, caller.lastMethod)
	}
	in, _ := json.Marshal(EditorKeyEvent{Key: "i", Text: "i", Document: EditorDocumentSnapshot{ID: "doc1", Version: 3}})
	out, err := caller.lastCB(in)
	if err != nil {
		t.Fatalf("key callback: %v", err)
	}
	var keyResp EditorKeyResponse
	if err := json.Unmarshal(out, &keyResp); err != nil {
		t.Fatalf("decode keyResp: %v", err)
	}
	if !keyResp.Consumed || keyResp.CapturePrintable == nil || *keyResp.CapturePrintable {
		t.Fatalf("unexpected keyResp: %+v", keyResp)
	}

	caller.resp, _ = json.Marshal(ActiveDocumentResponse{
		HasDocument: true,
		Document:    &EditorDocumentSnapshot{ID: "doc1", Text: "hello", Version: 7},
	})
	docResp, err := client.ActiveDocument()
	if err != nil || !docResp.HasDocument || docResp.Document == nil || docResp.Document.Version != 7 {
		t.Fatalf("ActiveDocument = %+v, err=%v", docResp, err)
	}

	caller.resp, _ = json.Marshal(ApplyEditResponse{Applied: true, Version: 8})
	start, end := 0, 5
	editResp, err := client.ApplyEdit(ApplyEditRequest{
		ExpectedVersion: 7,
		Edits:           []EditorTextEdit{{StartOffsetUTF8: &start, EndOffsetUTF8: &end, Text: "world"}},
	})
	if err != nil || !editResp.Applied || editResp.Version != 8 {
		t.Fatalf("ApplyEdit = %+v, err=%v", editResp, err)
	}

	caller.resp, _ = json.Marshal(ExecuteActionResponse{Executed: true, ActionID: "edit.find"})
	actResp, err := client.ExecuteAction("edit.find", "editor")
	if err != nil || !actResp.Executed {
		t.Fatalf("ExecuteAction = %+v, err=%v", actResp, err)
	}

	caller.resp, _ = json.Marshal(DocumentCommandResponse{OK: true})
	cmdResp, err := client.DocumentCommand(DocCmdSave)
	if err != nil || !cmdResp.OK {
		t.Fatalf("DocumentCommand = %+v, err=%v", cmdResp, err)
	}

	caller.resp, _ = json.Marshal(ClipboardResponse{Text: "yanked"})
	clip, err := client.ReadClipboard()
	if err != nil || clip != "yanked" {
		t.Fatalf("ReadClipboard = %q, err=%v", clip, err)
	}
}
