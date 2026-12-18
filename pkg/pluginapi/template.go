package pluginapi

import (
	"fmt"
	"strings"
)

// PluginTemplateSpec describes metadata used to scaffold a Go -buildmode=c-shared
// NativeIDEA native extension project.
type PluginTemplateSpec struct {
	ID          string // e.g. "acme.hello"
	Name        string // e.g. "Hello Plugin"
	Publisher   string // e.g. "acme"
	Version     string // e.g. "0.1.0"
	Description string
	Category    string
	Repository  string
	Target      string // e.g. "macos_arm64"
	LibRelPath  string // e.g. "lib/libhello.dylib"
	Format      string // "dylib", "so", or "dll"
	SHA256      string
}

// RenderPluginManifest returns a valid nativeidea-plugin.yaml document.
func RenderPluginManifest(spec PluginTemplateSpec) string {
	category := spec.Category
	if category == "" {
		category = "Tools"
	}
	actionID := spec.ID + ".run"
	viewID := spec.ID + ".panel"
	return fmt.Sprintf(`schema_version: 1
id: %s
name: %q
publisher: %s
version: %q
min_ide_version: "0.1.0"
description: %q
category: %q
repository: %q
permissions:
  - host_service
  - log
activation_events:
  - onCommand:%s
  - onView:%s
contributes:
  actions:
    - id: %s
      title: %q
      menu: Tools
  tool_windows:
    - id: %s
      title: %q
      slot: right_top
`, spec.ID, spec.Name, spec.Publisher, spec.Version, spec.Description, category, spec.Repository,
		actionID, viewID, actionID, spec.Name, viewID, spec.Name)
}

// RenderNativeExtManifest returns a strict nativeext.yaml document compatible
// with nativeext.ParseManifest (KnownFields(true)) and unload_policy: resident
// required by Go -buildmode=c-shared libraries.
func RenderNativeExtManifest(spec PluginTemplateSpec) string {
	var shaLine string
	if strings.TrimSpace(spec.SHA256) != "" {
		shaLine = fmt.Sprintf("\n    sha256: %q", strings.TrimSpace(spec.SHA256))
	}
	return fmt.Sprintf(`schema_version: 1
id: %s
name: %q
version: %q
abi:
  major: 1
  minor: 0
unload_policy: resident
capabilities:
  required:
    - host_service
  optional:
    - log
targets:
  %s:
    path: %s
    format: %s%s
`, spec.ID, spec.Name, spec.Version, spec.Target, spec.LibRelPath, spec.Format, shaLine)
}

// RenderGoCSharedSource returns a complete main.go source file that compiles
// with `go build -buildmode=c-shared` against nsgo_nativeext.h and uses
// pkg/pluginapi types to register an action and declarative native tool window.
func RenderGoCSharedSource(spec PluginTemplateSpec) string {
	actionID := spec.ID + ".run"
	viewID := spec.ID + ".panel"
	return fmt.Sprintf(`package main

/*
#include "nsgo_nativeext.h"
#include <stdlib.h>
#include <string.h>

static nsgo_nativeext_status_t call_invoke_host(
	const nsgo_nativeext_host_v1 *h,
	nsgo_nativeext_invoke_v1 *req
) {
	return h->invoke_host(h->host_handle, req);
}

static nsgo_nativeext_status_t call_log(
	const nsgo_nativeext_host_v1 *h,
	uint32_t level,
	const uint8_t *ptr,
	uint64_t len
) {
	return h->log(h->host_handle, level, ptr, len);
}

extern nsgo_nativeext_status_t go_init(
	nsgo_nativeext_host_v1 *host,
	nsgo_nativeext_bytes_v1 *config,
	nsgo_nativeext_handle_t *out_instance
);
extern nsgo_nativeext_status_t go_activate(nsgo_nativeext_handle_t instance);
extern nsgo_nativeext_status_t go_deactivate(nsgo_nativeext_handle_t instance);
extern nsgo_nativeext_status_t go_destroy(nsgo_nativeext_handle_t instance);
extern nsgo_nativeext_status_t go_handler(
	nsgo_nativeext_handle_t instance,
	nsgo_nativeext_handle_t handle,
	nsgo_nativeext_bytes_v1 *input,
	nsgo_nativeext_buffer_v1 *output,
	uintptr_t user_data
);

static nsgo_nativeext_status_t wrap_init(
	const nsgo_nativeext_host_v1 *host,
	const nsgo_nativeext_bytes_v1 *config,
	nsgo_nativeext_handle_t *out_instance
) {
	return go_init((nsgo_nativeext_host_v1 *)host, (nsgo_nativeext_bytes_v1 *)config, out_instance);
}

static nsgo_nativeext_status_t wrap_handler(
	nsgo_nativeext_handle_t instance,
	nsgo_nativeext_handle_t handle,
	const nsgo_nativeext_bytes_v1 *input,
	nsgo_nativeext_buffer_v1 *output,
	uintptr_t user_data
) {
	return go_handler(instance, handle, (nsgo_nativeext_bytes_v1 *)input, output, user_data);
}

static nsgo_nativeext_handler_fn get_handler_fn(void) {
	return wrap_handler;
}

static void fill_descriptor(
	nsgo_nativeext_descriptor_v1 *out,
	const char *id,
	const char *name,
	const char *version
) {
	out->struct_size = (uint32_t)sizeof(*out);
	out->abi_major = NSGO_NATIVEEXT_ABI_MAJOR;
	out->abi_minor = NSGO_NATIVEEXT_ABI_MINOR;
	out->flags = NSGO_NATIVEEXT_FLAG_NONE; // Go c-shared must stay resident
	out->required_capabilities = NSGO_NATIVEEXT_CAP_HOST_SERVICE;
	out->optional_capabilities = NSGO_NATIVEEXT_CAP_LOG;
	out->id.ptr = (const uint8_t *)id;
	out->id.len = (uint64_t)strlen(id);
	out->name.ptr = (const uint8_t *)name;
	out->name.len = (uint64_t)strlen(name);
	out->version.ptr = (const uint8_t *)version;
	out->version.len = (uint64_t)strlen(version);
	out->initialize = wrap_init;
	out->activate = go_activate;
	out->deactivate = go_deactivate;
	out->destroy = go_destroy;
	out->invoke = NULL;
}
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi"
)

var (
	pluginMu     sync.Mutex
	hostTable    C.nsgo_nativeext_host_v1
	client       *pluginapi.Client
	callbacks    = map[uintptr]pluginapi.CallbackHandler{}
	nextCallback uintptr = 1

	cPluginID      = C.CString(%q)
	cPluginName    = C.CString(%q)
	cPluginVersion = C.CString(%q)
)

type cHostCaller struct{}

func (cHostCaller) InvokeHost(service, method string, payload []byte, cb pluginapi.CallbackHandler) (pluginapi.Handle, []byte, error) {
	cSvc := C.CBytes([]byte(service))
	defer C.free(cSvc)
	cMeth := C.CBytes([]byte(method))
	defer C.free(cMeth)
	var cPay unsafe.Pointer
	if len(payload) > 0 {
		cPay = C.CBytes(payload)
		defer C.free(cPay)
	}
	cOutBuf := C.malloc(4096)
	defer C.free(cOutBuf)
	cOut := (*C.nsgo_nativeext_buffer_v1)(C.calloc(1, C.size_t(unsafe.Sizeof(C.nsgo_nativeext_buffer_v1{}))))
	defer C.free(unsafe.Pointer(cOut))
	cOut.ptr = (*C.uint8_t)(cOutBuf)
	cOut.cap = 4096

	var req C.nsgo_nativeext_invoke_v1
	req.struct_size = C.uint32_t(unsafe.Sizeof(req))
	req.service = C.nsgo_nativeext_bytes_v1{ptr: (*C.uint8_t)(cSvc), len: C.uint64_t(len(service))}
	req.method = C.nsgo_nativeext_bytes_v1{ptr: (*C.uint8_t)(cMeth), len: C.uint64_t(len(method))}
	if cPay != nil {
		req.payload = C.nsgo_nativeext_bytes_v1{ptr: (*C.uint8_t)(cPay), len: C.uint64_t(len(payload))}
	}
	req.output = cOut
	if cb != nil {
		pluginMu.Lock()
		id := nextCallback
		nextCallback++
		callbacks[id] = cb
		pluginMu.Unlock()
		req.callback = C.get_handler_fn()
		req.user_data = C.uintptr_t(id)
	}

	st := C.call_invoke_host(&hostTable, &req)
	if st != C.NSGO_NATIVEEXT_OK {
		return 0, nil, fmt.Errorf("invoke_host %%s.%%s failed: status %%d", service, method, int(st))
	}
	var outCopy []byte
	if cOut.len > 0 {
		outCopy = C.GoBytes(cOutBuf, C.int(cOut.len))
	}
	return pluginapi.Handle(req.out_handle), outCopy, nil
}

//export go_init
func go_init(host *C.nsgo_nativeext_host_v1, config *C.nsgo_nativeext_bytes_v1, outInstance *C.nsgo_nativeext_handle_t) C.nsgo_nativeext_status_t {
	_ = config
	if host == nil || outInstance == nil {
		return C.NSGO_NATIVEEXT_ERR_INVALID_ARG
	}
	hostTable = *host
	client = pluginapi.NewClient(cHostCaller{})
	*outInstance = 1
	return C.NSGO_NATIVEEXT_OK
}

//export go_activate
func go_activate(instance C.nsgo_nativeext_handle_t) C.nsgo_nativeext_status_t {
	_ = instance
	if _, err := client.RegisterAction(pluginapi.RegisterActionRequest{
		ID:    %q,
		Title: %q,
		Menu:  "Tools",
	}, func(ev pluginapi.ActionInvokeEvent) (pluginapi.ActionInvokeResult, error) {
		_ = client.ShowBalloon(pluginapi.ShowBalloonRequest{
			Title:    %q,
			Body:     "Action executed from Go c-shared plugin",
			Severity: pluginapi.SeverityInfo,
		})
		return pluginapi.ActionInvokeResult{OK: true, Message: "ran"}, nil
	}); err != nil {
		return C.NSGO_NATIVEEXT_ERR_EXTENSION
	}
	if _, err := client.RegisterToolWindow(pluginapi.RegisterToolWindowRequest{
		ID:    %q,
		Title: %q,
		Slot:  pluginapi.SlotRightTop,
		Root: pluginapi.ViewNode{
			Type: pluginapi.NodeColumn,
			Children: []pluginapi.ViewNode{
				{Type: pluginapi.NodeHeading, Text: %q},
				{Type: pluginapi.NodeText, ID: "status", Text: "Ready"},
			},
		},
	}, nil); err != nil {
		return C.NSGO_NATIVEEXT_ERR_EXTENSION
	}
	return C.NSGO_NATIVEEXT_OK
}

//export go_deactivate
func go_deactivate(instance C.nsgo_nativeext_handle_t) C.nsgo_nativeext_status_t {
	_ = instance
	pluginMu.Lock()
	clear(callbacks)
	pluginMu.Unlock()
	return C.NSGO_NATIVEEXT_OK
}

//export go_destroy
func go_destroy(instance C.nsgo_nativeext_handle_t) C.nsgo_nativeext_status_t {
	_ = instance
	return C.NSGO_NATIVEEXT_OK
}

//export go_handler
func go_handler(instance C.nsgo_nativeext_handle_t, resHandle C.nsgo_nativeext_handle_t, input *C.nsgo_nativeext_bytes_v1, output *C.nsgo_nativeext_buffer_v1, userData C.uintptr_t) C.nsgo_nativeext_status_t {
	_, _ = instance, resHandle
	pluginMu.Lock()
	cb := callbacks[uintptr(userData)]
	pluginMu.Unlock()
	if cb == nil {
		return C.NSGO_NATIVEEXT_ERR_NOT_FOUND
	}
	var inBytes []byte
	if input != nil && input.ptr != nil && input.len > 0 {
		inBytes = C.GoBytes(unsafe.Pointer(input.ptr), C.int(input.len))
	}
	res, err := cb(inBytes)
	if err != nil {
		return C.NSGO_NATIVEEXT_ERR_EXTENSION
	}
	if output != nil && len(res) > 0 {
		if uint64(len(res)) > uint64(output.cap) {
			output.len = C.uint64_t(len(res))
			return C.NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL
		}
		C.memcpy(unsafe.Pointer(output.ptr), unsafe.Pointer(&res[0]), C.size_t(len(res)))
		output.len = C.uint64_t(len(res))
	}
	return C.NSGO_NATIVEEXT_OK
}

//export nsgo_nativeext_entry_v1
func nsgo_nativeext_entry_v1(handshake *C.nsgo_nativeext_handshake_v1, out *C.nsgo_nativeext_descriptor_v1) C.nsgo_nativeext_status_t {
	if handshake == nil || out == nil {
		return C.NSGO_NATIVEEXT_ERR_ABI_MISMATCH
	}
	C.fill_descriptor(out, cPluginID, cPluginName, cPluginVersion)
	return C.NSGO_NATIVEEXT_OK
}

func main() {}
`, spec.ID, spec.Name, spec.Version, actionID, spec.Name, spec.Name, viewID, spec.Name, spec.Name)
}
