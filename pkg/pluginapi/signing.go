package pluginapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SignatureSchemaVersion is the current schema version of SIGNATURE.json.
const SignatureSchemaVersion = 1

// SignatureFileName is the canonical signature file inside a .niplugin archive.
const SignatureFileName = "SIGNATURE.json"

// PackageSignature records the Ed25519 publisher signature (and optional
// community marketplace registry signature) over canonical plugin metadata and
// file SHA-256 digests.
type PackageSignature struct {
	SchemaVersion      int               `json:"schema_version"`
	PluginID           string            `json:"plugin_id"`
	Version            string            `json:"version"`
	Target             string            `json:"target"`
	Files              map[string]string `json:"files"`
	PublisherKeyID     string            `json:"publisher_key_id,omitempty"`
	PublisherPublicKey string            `json:"publisher_public_key,omitempty"`
	PublisherSignature string            `json:"publisher_signature"`
	RegistryKeyID      string            `json:"registry_key_id,omitempty"`
	RegistrySignature  string            `json:"registry_signature,omitempty"`
}

// CanonicalSignaturePayload builds the deterministic bytes signed by Ed25519
// keys over pluginID, version, target, and sorted slash-normalized file digests.
func CanonicalSignaturePayload(pluginID, version, target string, files map[string]string) []byte {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var buf bytes.Buffer
	buf.WriteString("nativeidea-plugin-sig-v1\n")
	buf.WriteString(strings.TrimSpace(pluginID))
	buf.WriteByte('\n')
	buf.WriteString(strings.TrimSpace(version))
	buf.WriteByte('\n')
	buf.WriteString(strings.TrimSpace(target))
	buf.WriteByte('\n')
	for _, k := range keys {
		buf.WriteString(k)
		buf.WriteByte(' ')
		buf.WriteString(strings.ToLower(strings.TrimSpace(files[k])))
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

// HashDirectory computes lowercase hex SHA-256 digests for every regular file
// under dir (excluding SIGNATURE.json), keyed by slash-normalized relative paths.
func HashDirectory(dir string) (map[string]string, error) {
	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("pluginapi: symlink not permitted in package: %s", path)
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == SignatureFileName {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// SignDirectory hashes all files in dir and creates a PackageSignature signed
// with privKey. If writeFile is true, SIGNATURE.json is written inside dir.
func SignDirectory(dir, pluginID, version, target, keyID string, privKey ed25519.PrivateKey, writeFile bool) (*PackageSignature, error) {
	if len(privKey) != ed25519.PrivateKeySize {
		return nil, errors.New("pluginapi: invalid Ed25519 private key size")
	}
	files, err := HashDirectory(dir)
	if err != nil {
		return nil, err
	}
	pubKey := privKey.Public().(ed25519.PublicKey)
	payload := CanonicalSignaturePayload(pluginID, version, target, files)
	sig := ed25519.Sign(privKey, payload)

	pkgSig := &PackageSignature{
		SchemaVersion:      SignatureSchemaVersion,
		PluginID:           pluginID,
		Version:            version,
		Target:             target,
		Files:              files,
		PublisherKeyID:     keyID,
		PublisherPublicKey: base64.StdEncoding.EncodeToString(pubKey),
		PublisherSignature: base64.StdEncoding.EncodeToString(sig),
	}
	if writeFile {
		encoded, err := json.MarshalIndent(pkgSig, "", "  ")
		if err != nil {
			return nil, err
		}
		encoded = append(encoded, '\n')
		if err := os.WriteFile(filepath.Join(dir, SignatureFileName), encoded, 0o600); err != nil {
			return nil, err
		}
	}
	return pkgSig, nil
}

// AddRegistrySignature countersigns an existing PackageSignature with a
// marketplace registry Ed25519 key.
func AddRegistrySignature(sig *PackageSignature, registryKeyID string, registryPriv ed25519.PrivateKey) error {
	if sig == nil {
		return errors.New("pluginapi: nil signature")
	}
	if len(registryPriv) != ed25519.PrivateKeySize {
		return errors.New("pluginapi: invalid Ed25519 private key size")
	}
	payload := CanonicalSignaturePayload(sig.PluginID, sig.Version, sig.Target, sig.Files)
	sig.RegistryKeyID = registryKeyID
	sig.RegistrySignature = base64.StdEncoding.EncodeToString(ed25519.Sign(registryPriv, payload))
	return nil
}

// DecodePublicKey decodes a base64 or hex encoded Ed25519 public key.
func DecodePublicKey(encoded string) (ed25519.PublicKey, error) {
	s := strings.TrimSpace(encoded)
	if s == "" {
		return nil, errors.New("pluginapi: empty public key")
	}
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil && len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	if raw, err := base64.RawStdEncoding.DecodeString(s); err == nil && len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	if raw, err := hex.DecodeString(s); err == nil && len(raw) == ed25519.PublicKeySize {
		return ed25519.PublicKey(raw), nil
	}
	return nil, errors.New("pluginapi: invalid Ed25519 public key encoding")
}

// VerifyPublisherSignature verifies sig.PublisherSignature using pubKey.
func VerifyPublisherSignature(sig *PackageSignature, pubKey ed25519.PublicKey) error {
	if sig == nil {
		return errors.New("pluginapi: nil signature")
	}
	if len(pubKey) != ed25519.PublicKeySize {
		return errors.New("pluginapi: invalid Ed25519 public key size")
	}
	rawSig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sig.PublisherSignature))
	if err != nil || len(rawSig) != ed25519.SignatureSize {
		return errors.New("pluginapi: malformed publisher signature")
	}
	payload := CanonicalSignaturePayload(sig.PluginID, sig.Version, sig.Target, sig.Files)
	if !ed25519.Verify(pubKey, payload, rawSig) {
		return errors.New("pluginapi: invalid publisher signature")
	}
	return nil
}

// VerifyRegistrySignature verifies sig.RegistrySignature using pubKey.
func VerifyRegistrySignature(sig *PackageSignature, pubKey ed25519.PublicKey) error {
	if sig == nil || strings.TrimSpace(sig.RegistrySignature) == "" {
		return errors.New("pluginapi: missing registry signature")
	}
	if len(pubKey) != ed25519.PublicKeySize {
		return errors.New("pluginapi: invalid Ed25519 public key size")
	}
	rawSig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sig.RegistrySignature))
	if err != nil || len(rawSig) != ed25519.SignatureSize {
		return errors.New("pluginapi: malformed registry signature")
	}
	payload := CanonicalSignaturePayload(sig.PluginID, sig.Version, sig.Target, sig.Files)
	if !ed25519.Verify(pubKey, payload, rawSig) {
		return errors.New("pluginapi: invalid registry signature")
	}
	return nil
}
