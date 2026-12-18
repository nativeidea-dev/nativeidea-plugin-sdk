// Command nativeidea-plugin provides pure-Go developer utilities for authoring,
// signing, verifying, and packaging NativeIDEA .niplugin archives.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nativeidea-dev/nativeidea-plugin-sdk/pkg/pluginapi"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "nativeidea-plugin: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("missing subcommand")
	}
	switch args[0] {
	case "header":
		return runHeader(args[1:], stdout)
	case "keygen":
		return runKeygen(args[1:], stdout)
	case "sign":
		return runSign(args[1:], stdout)
	case "verify":
		return runVerify(args[1:], stdout)
	case "pack":
		return runPack(args[1:], stdout)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: nativeidea-plugin <subcommand> [flags]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Subcommands:")
	fmt.Fprintln(w, "  header   Write nsgo_nativeext.h C ABI header")
	fmt.Fprintln(w, "  keygen   Generate a new Ed25519 publisher key pair")
	fmt.Fprintln(w, "  sign     Sign a staged plugin directory and write SIGNATURE.json")
	fmt.Fprintln(w, "  verify   Verify SIGNATURE.json and file digests in a plugin directory")
	fmt.Fprintln(w, "  pack     Pack a staged plugin directory into a deterministic .niplugin ZIP")
}

func runHeader(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("header", flag.ContinueOnError)
	out := fs.String("out", "nsgo_nativeext.h", "output header path (or '-' for stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "-" {
		_, err := io.WriteString(stdout, pluginapi.CHeader())
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, []byte(pluginapi.CHeader()), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %s\n", *out)
	return nil
}

func runKeygen(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	out := fs.String("out", "publisher.key", "private key output path (0600, base64-encoded Ed25519 private key)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	privB64 := base64.StdEncoding.EncodeToString(priv) + "\n"
	if err := os.WriteFile(*out, []byte(privB64), 0o600); err != nil {
		return err
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	pubPath := *out + ".pub"
	if err := os.WriteFile(pubPath, []byte(pubB64+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "private_key: %s\npublic_key_file: %s\npublic_key: %s\n", *out, pubPath, pubB64)
	return nil
}

func runSign(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	dir := fs.String("dir", ".", "staged plugin directory")
	pluginID := fs.String("id", "", "plugin ID (e.g. acme.hello)")
	version := fs.String("version", "", "plugin semver version (e.g. 1.0.0)")
	target := fs.String("target", "universal", "target platform (e.g. macos_arm64, windows_x64, linux_x64, universal)")
	keyID := fs.String("key-id", "", "publisher key identifier")
	privPath := fs.String("priv", "", "path to base64-encoded Ed25519 private key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*pluginID) == "" || strings.TrimSpace(*version) == "" || strings.TrimSpace(*privPath) == "" {
		return errors.New("sign requires -id, -version, and -priv")
	}
	rawKey, err := os.ReadFile(*privPath)
	if err != nil {
		return err
	}
	privBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(rawKey)))
	if err != nil || len(privBytes) != ed25519.PrivateKeySize {
		return errors.New("invalid base64 Ed25519 private key")
	}
	sig, err := pluginapi.SignDirectory(*dir, *pluginID, *version, *target, *keyID, ed25519.PrivateKey(privBytes), true)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "signed %s@%s (%s) with %d files -> %s\n",
		sig.PluginID, sig.Version, sig.Target, len(sig.Files), filepath.Join(*dir, pluginapi.SignatureFileName))
	return nil
}

func runVerify(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	dir := fs.String("dir", ".", "staged plugin directory")
	pubStr := fs.String("pub", "", "base64/hex Ed25519 public key (optional; defaults to embedded publisher_public_key)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rawSig, err := os.ReadFile(filepath.Join(*dir, pluginapi.SignatureFileName))
	if err != nil {
		return err
	}
	var sig pluginapi.PackageSignature
	if err := json.Unmarshal(rawSig, &sig); err != nil {
		return err
	}
	actual, err := pluginapi.HashDirectory(*dir)
	if err != nil {
		return err
	}
	if len(actual) != len(sig.Files) {
		return fmt.Errorf("file count mismatch: directory has %d files, signature has %d", len(actual), len(sig.Files))
	}
	for rel, hash := range actual {
		want, ok := sig.Files[rel]
		if !ok {
			return fmt.Errorf("unsigned file present: %s", rel)
		}
		if !strings.EqualFold(hash, strings.TrimSpace(want)) {
			return fmt.Errorf("sha256 mismatch for %s", rel)
		}
	}
	keyEncoded := strings.TrimSpace(*pubStr)
	if keyEncoded == "" {
		keyEncoded = sig.PublisherPublicKey
	}
	pub, err := pluginapi.DecodePublicKey(keyEncoded)
	if err != nil {
		return err
	}
	if err := pluginapi.VerifyPublisherSignature(&sig, pub); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "verified %s@%s (%s): %d files OK\n", sig.PluginID, sig.Version, sig.Target, len(sig.Files))
	return nil
}

func runPack(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	dir := fs.String("dir", ".", "staged plugin directory")
	out := fs.String("out", "", "output .niplugin archive path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*out) == "" {
		return errors.New("pack requires -out")
	}
	data, err := pluginapi.BuildPackageZIP(*dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	fmt.Fprintf(stdout, "packed %s (%d bytes, sha256=%s)\n", *out, len(data), hex.EncodeToString(sum[:]))
	return nil
}
