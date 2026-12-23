package pluginapi

import "fmt"

// Method names for nativeidea.secrets.v1 and nativeidea.ssh.v1.
const (
	// nativeidea.secrets.v1
	MethodSecretsAvailable = "available"
	MethodSecretsGet       = "get"
	MethodSecretsSet       = "set"
	MethodSecretsDelete    = "delete"

	// nativeidea.ssh.v1
	MethodSSHListProfiles = "listProfiles"
	MethodSSHOpenTunnel   = "openTunnel"
	MethodSSHCloseTunnel  = "closeTunnel"
)

// Authentication types reported by SSHProfileInfo.AuthType.
const (
	SSHAuthTypePassword            = "password"
	SSHAuthTypeKey                 = "key"
	SSHAuthTypeAgent               = "agent"
	SSHAuthTypeKeyboardInteractive = "keyboard-interactive"
)

// --- nativeidea.secrets.v1 ---

// SecretsAvailableResponse reports whether the host OS keychain/credential store
// is available to the calling plugin. When the plugin lacks the "secrets"
// permission or no keychain backend is available, Available is false.
type SecretsAvailableResponse struct {
	Available bool `json:"available"`
}

// SecretsGetRequest fetches a plugin-scoped secret by key from the OS keychain.
type SecretsGetRequest struct {
	Key string `json:"key"`
}

// SecretsGetResponse carries a retrieved secret value if present.
// String and GoString redact Value to prevent accidental secret leakage in logs.
type SecretsGetResponse struct {
	Value string `json:"value,omitempty"`
	Found bool   `json:"found"`
}

// String redacts Value so formatting with %v/%+v/%s never leaks secret material.
func (r SecretsGetResponse) String() string {
	return fmt.Sprintf("SecretsGetResponse{Found:%t, Value:[REDACTED]}", r.Found)
}

// GoString redacts Value so formatting with %#v never leaks secret material.
func (r SecretsGetResponse) GoString() string {
	return fmt.Sprintf("pluginapi.SecretsGetResponse{Value:\"[REDACTED]\", Found:%t}", r.Found)
}

// SecretsSetRequest stores or replaces a plugin-scoped secret in the OS keychain.
// String and GoString redact Value to prevent accidental secret leakage in logs.
type SecretsSetRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// String redacts Value so formatting with %v/%+v/%s never leaks secret material.
func (r SecretsSetRequest) String() string {
	return fmt.Sprintf("SecretsSetRequest{Key:%q, Value:[REDACTED]}", r.Key)
}

// GoString redacts Value so formatting with %#v never leaks secret material.
func (r SecretsSetRequest) GoString() string {
	return fmt.Sprintf("pluginapi.SecretsSetRequest{Key:%q, Value:\"[REDACTED]\"}", r.Key)
}

// SecretsDeleteRequest removes a plugin-scoped secret from the OS keychain.
type SecretsDeleteRequest struct {
	Key string `json:"key"`
}

// --- nativeidea.ssh.v1 ---

// SSHProfileInfo describes a host-configured SSH profile reusable by plugins
// (gated by the "ssh_tunnel" permission).
// AuthType is one of "password", "key", "agent", or "keyboard-interactive".
type SSHProfileInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port,omitempty"`
	User     string `json:"user,omitempty"`
	AuthType string `json:"auth_type,omitempty"` // "password", "key", "agent", "keyboard-interactive"
}

// SSHListProfilesResponse lists SSH profiles configured in the NativeIDEA host.
type SSHListProfilesResponse struct {
	Profiles []SSHProfileInfo `json:"profiles"`
}

// SSHOpenTunnelRequest opens a local loopback TCP tunnel through a host SSH profile
// to RemoteHost:RemotePort. The tunnel is bound to the returned Handle and closed
// automatically when the plugin deactivates, or earlier via CloseSSHTunnel.
type SSHOpenTunnelRequest struct {
	ProfileID  string `json:"profile_id"`
	RemoteHost string `json:"remote_host"`
	RemotePort int    `json:"remote_port"`
}

// SSHOpenTunnelResponse reports the bound local loopback endpoint, tunnel ID,
// and resource handle for an active SSH tunnel.
type SSHOpenTunnelResponse struct {
	TunnelID  string `json:"tunnel_id,omitempty"`
	LocalAddr string `json:"local_addr"`
	LocalHost string `json:"local_host,omitempty"`
	LocalPort int    `json:"local_port"`
	Handle    Handle `json:"handle,omitempty"`
}

// SSHCloseTunnelRequest explicitly closes an active SSH tunnel opened via
// openTunnel, releasing its local loopback listener and bound host handle so
// long-lived plugins do not leak tunnels across reconnects.
type SSHCloseTunnelRequest struct {
	TunnelID string `json:"tunnel_id,omitempty"`
	Handle   Handle `json:"handle,omitempty"`
}

// SecretsAvailable reports whether the host's plugin-isolated OS keychain is
// available to this plugin. Returns Available: false when the plugin lacks the
// "secrets" permission or no OS keychain backend is available.
func (c *Client) SecretsAvailable() (SecretsAvailableResponse, error) {
	var resp SecretsAvailableResponse
	_, err := c.callJSON(ServiceSecrets, MethodSecretsAvailable, nil, nil, &resp)
	return resp, err
}

// SecretsGet reads a plugin-scoped secret from the host OS keychain.
func (c *Client) SecretsGet(key string) (SecretsGetResponse, error) {
	var resp SecretsGetResponse
	_, err := c.callJSON(ServiceSecrets, MethodSecretsGet, SecretsGetRequest{Key: key}, nil, &resp)
	return resp, err
}

// SecretsSet writes a plugin-scoped secret to the host OS keychain.
func (c *Client) SecretsSet(key, value string) error {
	_, err := c.callJSON(ServiceSecrets, MethodSecretsSet, SecretsSetRequest{Key: key, Value: value}, nil, nil)
	return err
}

// SecretsDelete deletes a plugin-scoped secret from the host OS keychain.
func (c *Client) SecretsDelete(key string) error {
	_, err := c.callJSON(ServiceSecrets, MethodSecretsDelete, SecretsDeleteRequest{Key: key}, nil, nil)
	return err
}

// ListSSHProfiles returns host-configured SSH profiles available for tunneling.
func (c *Client) ListSSHProfiles() (SSHListProfilesResponse, error) {
	var resp SSHListProfilesResponse
	_, err := c.callJSON(ServiceSSH, MethodSSHListProfiles, nil, nil, &resp)
	return resp, err
}

// OpenSSHTunnel opens a Handle-bound local loopback tunnel through a host SSH profile.
// When the ABI returns a non-zero out_handle, it takes precedence in resp.Handle.
// Call CloseSSHTunnel to release the tunnel early; remaining tunnels are also
// automatically closed when the plugin deactivates.
func (c *Client) OpenSSHTunnel(req SSHOpenTunnelRequest) (SSHOpenTunnelResponse, error) {
	var resp SSHOpenTunnelResponse
	h, err := c.callJSON(ServiceSSH, MethodSSHOpenTunnel, req, nil, &resp)
	if err != nil {
		return SSHOpenTunnelResponse{}, err
	}
	if h != 0 {
		resp.Handle = h
	}
	return resp, nil
}

// CloseSSHTunnel explicitly closes an active SSH tunnel and releases its local
// loopback listener and bound host handle.
func (c *Client) CloseSSHTunnel(req SSHCloseTunnelRequest) error {
	_, err := c.callJSON(ServiceSSH, MethodSSHCloseTunnel, req, nil, nil)
	return err
}
