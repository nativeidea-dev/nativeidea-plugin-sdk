package pluginapi

import _ "embed"

//go:embed nsgo_nativeext.h
var nsgoNativeExtHeader string

// CHeader returns the NSGo nativeext v1 C ABI header (nsgo_nativeext.h)
// required to compile Go (-buildmode=c-shared), C, C++, Rust, Zig, or Swift
// native plugins for NativeIDEA.
func CHeader() string {
	return nsgoNativeExtHeader
}
