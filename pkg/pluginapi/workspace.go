package pluginapi

import "encoding/json"

// ServiceWorkspace is the versioned host service identifier for workspace context,
// rooted file discovery/reading, atomic multi-file edits, and document lifecycle events.
const ServiceWorkspace = "nativeidea.workspace.v1"

// Method names for nativeidea.workspace.v1.
const (
	MethodWorkspaceInfo               = "info"
	MethodWorkspaceFindFiles          = "findFiles"
	MethodWorkspaceReadFile           = "readFile"
	MethodWorkspaceApplyWorkspaceEdit = "applyWorkspaceEdit"
	MethodWorkspaceSubscribeEvents    = "subscribeEvents"
)

// Event names delivered by nativeidea.workspace.v1 subscribeEvents.
const (
	WorkspaceEventProjectOpened   = "project_opened"
	WorkspaceEventProjectClosed   = "project_closed"
	WorkspaceEventDocumentOpened  = "document_opened"
	WorkspaceEventDocumentChanged = "document_changed"
	WorkspaceEventDocumentSaved   = "document_saved"
	WorkspaceEventDocumentClosed  = "document_closed"
	WorkspaceEventActiveChanged   = "active_changed"
)

// WorkspaceDocumentInfo describes an open document tracked by the workbench.
type WorkspaceDocumentInfo struct {
	ID         string `json:"id"`
	Path       string `json:"path,omitempty"`
	LanguageID string `json:"language_id,omitempty"`
	Version    uint64 `json:"version"`
	Dirty      bool   `json:"dirty,omitempty"`
	ReadOnly   bool   `json:"read_only,omitempty"`
}

// WorkspaceInfoResponse describes the active project and currently open editor documents.
type WorkspaceInfoResponse struct {
	HasProject       bool                    `json:"has_project"`
	ProjectRoot      string                  `json:"project_root,omitempty"`
	Trusted          bool                    `json:"trusted,omitempty"`
	OpenDocuments    []WorkspaceDocumentInfo `json:"open_documents,omitempty"`
	ActiveDocumentID string                  `json:"active_document_id,omitempty"`
}

// WorkspaceFindFilesRequest discovers project-relative files matching glob filters
// while honoring host ignore rules (such as .git, target, build, node_modules).
type WorkspaceFindFilesRequest struct {
	IncludeGlobs []string `json:"include_globs,omitempty"`
	ExcludeGlobs []string `json:"exclude_globs,omitempty"`
	MaxResults   int      `json:"max_results,omitempty"`
}

// WorkspaceFindFilesResponse returns matched project-relative file paths.
type WorkspaceFindFilesResponse struct {
	Files     []string `json:"files"`
	Truncated bool     `json:"truncated,omitempty"`
}

// WorkspaceReadFileRequest reads a regular UTF-8 file inside the active project root.
// When PreferBuffer is true and the file is open in an editor, the host returns the
// in-memory draft buffer text instead of disk contents.
type WorkspaceReadFileRequest struct {
	Path         string `json:"path"`
	PreferBuffer bool   `json:"prefer_buffer,omitempty"`
	MaxBytes     int    `json:"max_bytes,omitempty"`
}

// WorkspaceReadFileResponse carries file contents read from the workspace or open buffer.
type WorkspaceReadFileResponse struct {
	Path       string `json:"path"`
	Text       string `json:"text"`
	Version    uint64 `json:"version,omitempty"`
	FromBuffer bool   `json:"from_buffer,omitempty"`
	ReadOnly   bool   `json:"read_only,omitempty"`
}

// WorkspaceCreateFile describes a new project-relative file to create as part of a workspace edit.
type WorkspaceCreateFile struct {
	Path             string `json:"path"`
	Text             string `json:"text"`
	OverwriteIfEmpty bool   `json:"overwrite_if_empty,omitempty"`
}

// WorkspaceEdit groups atomic multi-file text edits and/or file creations relative to the project root.
type WorkspaceEdit struct {
	CreateFiles []WorkspaceCreateFile         `json:"create_files,omitempty"`
	Edits       map[string][]LanguageTextEdit `json:"edits,omitempty"`
}

// ApplyWorkspaceEditRequest applies atomic multi-file edits and/or file creations inside
// the active trusted project. Open buffers receive atomic undo steps; unopened files are
// updated through the host's rooted save service.
type ApplyWorkspaceEditRequest struct {
	Title       string                        `json:"title,omitempty"`
	CreateFiles []WorkspaceCreateFile         `json:"create_files,omitempty"`
	Edits       map[string][]LanguageTextEdit `json:"edits,omitempty"`
	OpenFirst   bool                          `json:"open_first,omitempty"`
}

// ApplyWorkspaceEditResponse reports which project files were modified or created.
type ApplyWorkspaceEditResponse struct {
	Applied       bool     `json:"applied"`
	ModifiedFiles []string `json:"modified_files,omitempty"`
	CreatedFiles  []string `json:"created_files,omitempty"`
	Error         string   `json:"error,omitempty"`
}

// SubscribeWorkspaceEventsRequest subscribes a plugin callback to workspace and document
// lifecycle events. Leaving Events empty subscribes to all workspace events.
type SubscribeWorkspaceEventsRequest struct {
	Events           []string `json:"events,omitempty"`
	ChangeDebounceMs int      `json:"change_debounce_ms,omitempty"`
}

// WorkspaceEventDocument carries document metadata (and optional text) inside a WorkspaceEvent.
type WorkspaceEventDocument struct {
	ID          string `json:"id"`
	Path        string `json:"path,omitempty"`
	LanguageID  string `json:"language_id,omitempty"`
	Version     uint64 `json:"version"`
	Dirty       bool   `json:"dirty,omitempty"`
	ReadOnly    bool   `json:"read_only,omitempty"`
	Text        string `json:"text,omitempty"`
	TextOmitted bool   `json:"text_omitted,omitempty"`
}

// WorkspaceEvent is delivered to subscribers on project or document lifecycle changes.
type WorkspaceEvent struct {
	Event       string                  `json:"event"`
	ProjectRoot string                  `json:"project_root,omitempty"`
	Trusted     bool                    `json:"trusted,omitempty"`
	Document    *WorkspaceEventDocument `json:"document,omitempty"`
}

// WorkspaceInfo retrieves the current project root, trust state, and open documents.
func (c *Client) WorkspaceInfo() (WorkspaceInfoResponse, error) {
	var resp WorkspaceInfoResponse
	_, err := c.callJSON(ServiceWorkspace, MethodWorkspaceInfo, nil, nil, &resp)
	return resp, err
}

// FindWorkspaceFiles searches project-relative files matching optional include/exclude globs.
func (c *Client) FindWorkspaceFiles(req WorkspaceFindFilesRequest) (WorkspaceFindFilesResponse, error) {
	var resp WorkspaceFindFilesResponse
	_, err := c.callJSON(ServiceWorkspace, MethodWorkspaceFindFiles, req, nil, &resp)
	return resp, err
}

// ReadWorkspaceFile reads a project file (or its in-memory editor buffer when PreferBuffer is true).
func (c *Client) ReadWorkspaceFile(req WorkspaceReadFileRequest) (WorkspaceReadFileResponse, error) {
	var resp WorkspaceReadFileResponse
	_, err := c.callJSON(ServiceWorkspace, MethodWorkspaceReadFile, req, nil, &resp)
	return resp, err
}

// ApplyWorkspaceEdit atomically applies multi-file edits and/or file creations inside the workspace.
func (c *Client) ApplyWorkspaceEdit(req ApplyWorkspaceEditRequest) (ApplyWorkspaceEditResponse, error) {
	var resp ApplyWorkspaceEditResponse
	_, err := c.callJSON(ServiceWorkspace, MethodWorkspaceApplyWorkspaceEdit, req, nil, &resp)
	return resp, err
}

// SubscribeWorkspaceEvents subscribes a callback to workspace and document lifecycle events.
// The returned Handle automatically detaches the subscription on plugin deactivation.
func (c *Client) SubscribeWorkspaceEvents(req SubscribeWorkspaceEventsRequest, onEvent func(WorkspaceEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev WorkspaceEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onEvent(ev)
		}
	}
	return c.callJSON(ServiceWorkspace, MethodWorkspaceSubscribeEvents, req, cb, nil)
}
