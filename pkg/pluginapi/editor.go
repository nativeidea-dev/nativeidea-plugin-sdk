package pluginapi

import "encoding/json"

// Caret presentation shapes supported by nativeidea.editor.v1 setCaretShape.
const (
	CaretShapeBeam      = "beam"
	CaretShapeBlock     = "block"
	CaretShapeUnderline = "underline"
)

// Document commands supported by nativeidea.editor.v1 documentCommand.
const (
	DocCmdSave           = "save"
	DocCmdSaveAll        = "saveAll"
	DocCmdClose          = "close"
	DocCmdCloseAll       = "closeAll"
	DocCmdSaveAndClose   = "saveAndClose"
	DocCmdUndo           = "undo"
	DocCmdRedo           = "redo"
	DocCmdPageUp         = "pageUp"
	DocCmdPageDown       = "pageDown"
	DocCmdIndent         = "indent"
	DocCmdOutdent        = "outdent"
	DocCmdDeleteWordLeft = "deleteWordLeft"
	DocCmdMoveWordLeft   = "moveWordLeft"
)

// Clipboard operations supported by nativeidea.editor.v1 clipboard.
const (
	ClipboardOpRead  = "read"
	ClipboardOpWrite = "write"
)

// Prompt event types delivered to the openPrompt callback.
const (
	PromptEventChange = "change"
	PromptEventSubmit = "submit"
	PromptEventCancel = "cancel"
)

// EditorPosition identifies a zero-based line and UTF-16 column in a document.
type EditorPosition struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// EditorRange identifies a half-open range [Start, End) in UTF-16 coordinates.
type EditorRange struct {
	Start EditorPosition `json:"start"`
	End   EditorPosition `json:"end"`
}

// EditorSelection identifies a selection from Anchor to Head (the caret).
type EditorSelection struct {
	Anchor EditorPosition `json:"anchor"`
	Head   EditorPosition `json:"head"`
}

// EditorDocumentSnapshot describes the currently active editor document.
type EditorDocumentSnapshot struct {
	ID               string            `json:"id"`
	Path             string            `json:"path,omitempty"`
	LanguageID       string            `json:"language_id,omitempty"`
	Version          uint64            `json:"version"`
	Text             string            `json:"text"`
	Encoding         string            `json:"encoding,omitempty"`
	ReadOnly         bool              `json:"read_only,omitempty"`
	Dirty            bool              `json:"dirty,omitempty"`
	CaretOffsetUTF8  int               `json:"caret_offset_utf8"`
	CaretOffsetUTF16 int               `json:"caret_offset_utf16"`
	Caret            EditorPosition    `json:"caret"`
	Selections       []EditorSelection `json:"selections,omitempty"`
}

// ActiveDocumentResponse wraps the active document snapshot (HasDocument is false
// when no text editor is currently open).
type ActiveDocumentResponse struct {
	HasDocument bool                    `json:"has_document"`
	Document    *EditorDocumentSnapshot `json:"document,omitempty"`
}

// KeyModifiers captures active hardware modifier flags on a key event.
type KeyModifiers struct {
	Shift bool `json:"shift,omitempty"`
	Ctrl  bool `json:"ctrl,omitempty"`
	Alt   bool `json:"alt,omitempty"`
	Meta  bool `json:"meta,omitempty"`
}

// RegisterKeyInterceptorRequest registers a single modal key interceptor for
// focused text editors. While CapturePrintable is true (e.g. Normal/Visual/
// Operator-Pending/Replace modes), the host intercepts printable, navigation,
// and control keys through this single entry point. When CapturePrintable is
// false (Insert mode), regular typing and IME composition flow straight through
// to the native NSGo editor while InsertKeys (such as escape/ctrl+[) continue
// to reach the interceptor.
type RegisterKeyInterceptorRequest struct {
	ID               string   `json:"id"`
	CapturePrintable bool     `json:"capture_printable"`
	InsertKeys       []string `json:"insert_keys,omitempty"`
}

// SetKeyInterceptorModeRequest updates the capture mode and insert-mode keys of
// an already-registered key interceptor owned by the calling plugin.
type SetKeyInterceptorModeRequest struct {
	ID               string   `json:"id"`
	CapturePrintable bool     `json:"capture_printable"`
	InsertKeys       []string `json:"insert_keys,omitempty"`
	UpdateInsertKeys bool     `json:"update_insert_keys,omitempty"`
}

// EditorKeyEvent is delivered to the registered key interceptor callback when a
// focused editor receives a hardware key press outside of IME composition.
type EditorKeyEvent struct {
	Key       string                 `json:"key"`
	Text      string                 `json:"text,omitempty"`
	Modifiers KeyModifiers           `json:"modifiers,omitempty"`
	Repeat    bool                   `json:"repeat,omitempty"`
	ReadOnly  bool                   `json:"read_only,omitempty"`
	Document  EditorDocumentSnapshot `json:"document"`
}

// EditorKeyResponse is returned by a key interceptor callback.
type EditorKeyResponse struct {
	Consumed         bool     `json:"consumed"`
	CapturePrintable *bool    `json:"capture_printable,omitempty"`
	InsertKeys       []string `json:"insert_keys,omitempty"`
	UpdateInsertKeys bool     `json:"update_insert_keys,omitempty"`
}

// EditorTextEdit replaces either a UTF-8 byte range [StartOffsetUTF8, EndOffsetUTF8)
// or a UTF-16 Line/Column Range with Text.
type EditorTextEdit struct {
	StartOffsetUTF8 *int         `json:"start_offset_utf8,omitempty"`
	EndOffsetUTF8   *int         `json:"end_offset_utf8,omitempty"`
	Range           *EditorRange `json:"range,omitempty"`
	Text            string       `json:"text"`
}

// ApplyEditRequest applies version-checked atomic edits grouped as a single
// editor undo step.
type ApplyEditRequest struct {
	DocumentID      string            `json:"document_id,omitempty"`
	ExpectedVersion uint64            `json:"expected_version,omitempty"`
	Edits           []EditorTextEdit  `json:"edits"`
	Selections      []EditorSelection `json:"selections,omitempty"`
	CaretOffsetUTF8 *int              `json:"caret_offset_utf8,omitempty"`
	RevealCaret     bool              `json:"reveal_caret,omitempty"`
}

// ApplyEditResponse reports the document version and caret/selection state
// immediately after applying edits.
type ApplyEditResponse struct {
	Applied          bool              `json:"applied"`
	Version          uint64            `json:"version"`
	CaretOffsetUTF8  int               `json:"caret_offset_utf8"`
	CaretOffsetUTF16 int               `json:"caret_offset_utf16"`
	Caret            EditorPosition    `json:"caret"`
	Selections       []EditorSelection `json:"selections,omitempty"`
}

// SetSelectionRequest updates the active editor's caret and/or selections.
// Callers may supply explicit Selections (UTF-16 positions), a single
// AnchorOffsetUTF8/HeadOffsetUTF8 pair, or a collapsed CaretOffsetUTF8.
type SetSelectionRequest struct {
	DocumentID       string            `json:"document_id,omitempty"`
	ExpectedVersion  uint64            `json:"expected_version,omitempty"`
	Selections       []EditorSelection `json:"selections,omitempty"`
	CaretOffsetUTF8  *int              `json:"caret_offset_utf8,omitempty"`
	AnchorOffsetUTF8 *int              `json:"anchor_offset_utf8,omitempty"`
	HeadOffsetUTF8   *int              `json:"head_offset_utf8,omitempty"`
	RevealCaret      bool              `json:"reveal_caret,omitempty"`
}

// SetSelectionResponse reports the resolved caret/selection state.
type SetSelectionResponse struct {
	Version          uint64            `json:"version"`
	CaretOffsetUTF8  int               `json:"caret_offset_utf8"`
	CaretOffsetUTF16 int               `json:"caret_offset_utf16"`
	Caret            EditorPosition    `json:"caret"`
	Selections       []EditorSelection `json:"selections,omitempty"`
}

// SetCaretShapeRequest sets the active editor caret presentation
// ("beam", "block", or "underline").
type SetCaretShapeRequest struct {
	Shape string `json:"shape"`
}

// EditorHighlightRange specifies one highlighted span in a named highlight namespace.
type EditorHighlightRange struct {
	StartOffsetUTF8 *int         `json:"start_offset_utf8,omitempty"`
	EndOffsetUTF8   *int         `json:"end_offset_utf8,omitempty"`
	Range           *EditorRange `json:"range,omitempty"`
	Role            string       `json:"role,omitempty"` // "searchMatch" or "currentSearchMatch"
}

// SetHighlightsRequest replaces (or clears when Ranges is empty) the named
// highlight ranges on the active or specified document.
type SetHighlightsRequest struct {
	Namespace  string                 `json:"namespace"`
	DocumentID string                 `json:"document_id,omitempty"`
	Ranges     []EditorHighlightRange `json:"ranges,omitempty"`
}

// ExecuteActionRequest dispatches a NativeIDEA workbench action ID (including
// IntelliJ action aliases such as "GotoDeclaration"), optionally carrying
// structured JSON arguments for inter-plugin action invocation.
type ExecuteActionRequest struct {
	ActionID string          `json:"action_id"`
	Scope    string          `json:"scope,omitempty"` // defaults to "editor"
	Args     json.RawMessage `json:"args,omitempty"`
}

// ExecuteActionResponse reports whether the action was found and dispatched.
type ExecuteActionResponse struct {
	Executed bool   `json:"executed"`
	ActionID string `json:"action_id,omitempty"`
}

// DocumentCommandRequest invokes a structured editor/document command using
// NativeIDEA's native save/close/history flows.
type DocumentCommandRequest struct {
	Command string `json:"command"`
}

// DocumentCommandResponse reports the outcome of a document command.
type DocumentCommandResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// ClipboardRequest reads or writes the system clipboard.
type ClipboardRequest struct {
	Op   string `json:"op"` // "read" or "write"
	Text string `json:"text,omitempty"`
}

// ClipboardResponse carries text read from the system clipboard.
type ClipboardResponse struct {
	Text string `json:"text"`
}

// OpenPromptRequest opens an inline editor bottom prompt (for :, /, ?).
type OpenPromptRequest struct {
	ID           string `json:"id"`
	Prefix       string `json:"prefix"`
	InitialValue string `json:"initial_value,omitempty"`
	Placeholder  string `json:"placeholder,omitempty"`
	Error        string `json:"error,omitempty"`
}

// PromptEvent is delivered to the openPrompt callback on change, submit, or cancel.
type PromptEvent struct {
	ID        string `json:"id"`
	Prefix    string `json:"prefix"`
	EventType string `json:"event_type"` // "change", "submit", "cancel"
	Value     string `json:"value"`
}

// PromptResult is returned by the openPrompt callback to control prompt dismissal
// or inline error feedback.
type PromptResult struct {
	Close bool   `json:"close"`
	Error string `json:"error,omitempty"`
}

// EditorDiagnostic represents a diagnostic published by a native plugin for a file.
type EditorDiagnostic struct {
	Range    EditorRange `json:"range"`
	Severity string      `json:"severity,omitempty"` // "error", "warning", "info", "hint"
	Source   string      `json:"source,omitempty"`
	Code     string      `json:"code,omitempty"`
	Message  string      `json:"message"`
}

// SetDiagnosticsRequest publishes or clears diagnostics for a file path from a plugin.
type SetDiagnosticsRequest struct {
	Path        string             `json:"path"`
	Diagnostics []EditorDiagnostic `json:"diagnostics,omitempty"`
}

// EditorLocation identifies a file path and target position/range for navigation
// and multi-target choosers.
type EditorLocation struct {
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Column    int    `json:"column,omitempty"`
	EndLine   int    `json:"end_line,omitempty"`
	EndColumn int    `json:"end_column,omitempty"`
	Label     string `json:"label,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// OpenLocationRequest opens a project-relative or absolute file in the editor and
// moves the caret to the specified zero-based line and UTF-16 column.
type OpenLocationRequest struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Column  int    `json:"column,omitempty"`
	Preview bool   `json:"preview,omitempty"`
	Focus   bool   `json:"focus,omitempty"`
}

// OpenLocationResponse reports whether the host opened the requested location.
type OpenLocationResponse struct {
	Opened bool `json:"opened"`
}

// ShowLocationsRequest navigates directly when Locations contains one entry, or opens
// the host's native multi-location chooser popup when multiple entries are provided.
type ShowLocationsRequest struct {
	Title     string           `json:"title,omitempty"`
	Locations []EditorLocation `json:"locations"`
}

// ShowLocationsResponse reports whether the host navigated or displayed the chooser.
type ShowLocationsResponse struct {
	Shown bool `json:"shown"`
}

// GutterMarker describes a line-level gutter icon marker contributed by a plugin.
// Callers may supply a built-in IconName or sanitized inline SVG (IconSVG and optional
// IconSVGDark). When Targets is non-empty, clicking the marker can navigate directly
// (or open a target chooser) on the host without requiring a callback round-trip.
type GutterMarker struct {
	ID          string           `json:"id"`
	Line        int              `json:"line"`
	IconName    string           `json:"icon_name,omitempty"`
	IconSVG     string           `json:"icon_svg,omitempty"`
	IconSVGDark string           `json:"icon_svg_dark,omitempty"`
	Tooltip     string           `json:"tooltip,omitempty"`
	Group       string           `json:"group,omitempty"`
	Targets     []EditorLocation `json:"targets,omitempty"`
	Payload     string           `json:"payload,omitempty"`
}

// SetGutterMarkersRequest replaces (or clears when Markers is empty) all gutter markers
// owned by the calling plugin for a given namespace and document path.
type SetGutterMarkersRequest struct {
	Namespace string         `json:"namespace"`
	Path      string         `json:"path"`
	Markers   []GutterMarker `json:"markers,omitempty"`
}

// GutterMarkerClickEvent is delivered to the optional setGutterMarkers callback when
// the user clicks a marker whose action is handled by the plugin.
type GutterMarkerClickEvent struct {
	Namespace string `json:"namespace"`
	Path      string `json:"path"`
	MarkerID  string `json:"marker_id"`
	Line      int    `json:"line"`
	Payload   string `json:"payload,omitempty"`
}

// OpenVirtualDocumentRequest opens (or reveals) a virtual or scratch text document
// backed by the native editor without requiring a pre-existing workspace file.
//
// Host contract:
//   - Re-opening an already-open virtual document with the same ID reuses and
//     updates that document in place and focuses it when Focus is true.
//   - When ReadOnly is true, ApplyEdit calls targeting the document are rejected.
//   - When PersistPath is non-empty, it must resolve inside the plugin's
//     InitConfig.DataDir (data_dir); paths escaping data_dir are rejected.
type OpenVirtualDocumentRequest struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	LanguageID  string `json:"language_id,omitempty"`
	Content     string `json:"content,omitempty"`
	ReadOnly    bool   `json:"read_only,omitempty"`
	PersistPath string `json:"persist_path,omitempty"`
	Focus       bool   `json:"focus,omitempty"`
}

// OpenVirtualDocumentResponse returns the host document identifier and optional
// persistence path for an opened virtual/scratch document.
type OpenVirtualDocumentResponse struct {
	DocumentID string `json:"document_id"`
	Path       string `json:"path,omitempty"`
}

// GetDocumentRequest addresses an open editor document by DocumentID or Path.
// When both DocumentID and Path are specified, DocumentID takes precedence.
type GetDocumentRequest struct {
	DocumentID string `json:"document_id,omitempty"`
	Path       string `json:"path,omitempty"`
}

// GetDocumentResponse returns the requested document snapshot (matching
// ActiveDocumentResponse).
type GetDocumentResponse = ActiveDocumentResponse

// SetEditorToolbarRequest mounts or clears a declarative toolbar strip above
// matching open editor buffers.
//
// Matching & clearing semantics:
//   - Non-empty DocumentID, LanguageID, and Glob filters are combined with
//     logical AND (every specified criterion must match a buffer).
//   - Passing an empty Items slice clears/removes the toolbar registered under ID.
type SetEditorToolbarRequest struct {
	ID         string            `json:"id"`
	DocumentID string            `json:"document_id,omitempty"`
	LanguageID string            `json:"language_id,omitempty"`
	Glob       string            `json:"glob,omitempty"`
	Items      []ViewToolbarItem `json:"items,omitempty"`
}

// RegisterKeyInterceptor binds a single modal key interceptor on nativeidea.editor.v1.
func (c *Client) RegisterKeyInterceptor(req RegisterKeyInterceptorRequest, handler func(EditorKeyEvent) (EditorKeyResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev EditorKeyEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			res, err := handler(ev)
			if err != nil {
				return nil, err
			}
			return json.Marshal(res)
		}
	}
	return c.callJSON(ServiceEditor, MethodEditorRegisterKeyInterceptor, req, cb, nil)
}

// SetKeyInterceptorMode updates capture_printable and/or insert_keys for an active interceptor.
func (c *Client) SetKeyInterceptorMode(req SetKeyInterceptorModeRequest) error {
	_, err := c.callJSON(ServiceEditor, MethodEditorSetKeyInterceptorMode, req, nil, nil)
	return err
}

// ActiveDocument retrieves a snapshot of the currently active editor document.
func (c *Client) ActiveDocument() (ActiveDocumentResponse, error) {
	var resp ActiveDocumentResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorActiveDocument, nil, nil, &resp)
	return resp, err
}

// ApplyEdit applies version-checked atomic edits grouped as a single undo step.
func (c *Client) ApplyEdit(req ApplyEditRequest) (ApplyEditResponse, error) {
	var resp ApplyEditResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorApplyEdit, req, nil, &resp)
	return resp, err
}

// SetSelection updates the active editor caret and selection ranges.
func (c *Client) SetSelection(req SetSelectionRequest) (SetSelectionResponse, error) {
	var resp SetSelectionResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorSetSelection, req, nil, &resp)
	return resp, err
}

// SetCaretShape updates the active editor caret shape ("beam", "block", "underline").
func (c *Client) SetCaretShape(shape string) (Handle, error) {
	return c.callJSON(ServiceEditor, MethodEditorSetCaretShape, SetCaretShapeRequest{Shape: shape}, nil, nil)
}

// SetHighlights sets or clears named highlight ranges in the editor.
func (c *Client) SetHighlights(req SetHighlightsRequest) (Handle, error) {
	return c.callJSON(ServiceEditor, MethodEditorSetHighlights, req, nil, nil)
}

// ExecuteAction dispatches a NativeIDEA workbench action ID.
func (c *Client) ExecuteAction(actionID, scope string) (ExecuteActionResponse, error) {
	return c.ExecuteActionWithArgs(ExecuteActionRequest{
		ActionID: actionID,
		Scope:    scope,
	})
}

// ExecuteActionWithArgs dispatches a NativeIDEA workbench action ID with optional
// structured JSON arguments.
func (c *Client) ExecuteActionWithArgs(req ExecuteActionRequest) (ExecuteActionResponse, error) {
	var resp ExecuteActionResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorExecuteAction, req, nil, &resp)
	return resp, err
}

// DocumentCommand invokes a structured document command (save, saveAll, close, closeAll, saveAndClose, undo, redo, etc.).
func (c *Client) DocumentCommand(command string) (DocumentCommandResponse, error) {
	var resp DocumentCommandResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorDocumentCommand, DocumentCommandRequest{Command: command}, nil, &resp)
	return resp, err
}

// WriteClipboard writes text to the system clipboard.
func (c *Client) WriteClipboard(text string) error {
	_, err := c.callJSON(ServiceEditor, MethodEditorClipboard, ClipboardRequest{
		Op:   ClipboardOpWrite,
		Text: text,
	}, nil, nil)
	return err
}

// ReadClipboard reads the latest clipboard text synchronously (and refreshes the host cache).
func (c *Client) ReadClipboard() (string, error) {
	var resp ClipboardResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorClipboard, ClipboardRequest{
		Op: ClipboardOpRead,
	}, nil, &resp)
	return resp.Text, err
}

// ReadClipboardAsync reads the system clipboard asynchronously and delivers the text to onRead.
func (c *Client) ReadClipboardAsync(onRead func(text string) error) (Handle, error) {
	var cb CallbackHandler
	if onRead != nil {
		cb = func(input []byte) ([]byte, error) {
			var resp ClipboardResponse
			if len(input) > 0 {
				if err := json.Unmarshal(input, &resp); err != nil {
					return nil, err
				}
			}
			return nil, onRead(resp.Text)
		}
	}
	return c.callJSON(ServiceEditor, MethodEditorClipboard, ClipboardRequest{
		Op: ClipboardOpRead,
	}, cb, nil)
}

// OpenPrompt opens an inline bottom prompt in the active editor (e.g. :, /, ?).
func (c *Client) OpenPrompt(req OpenPromptRequest, onEvent func(PromptEvent) (PromptResult, error)) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev PromptEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			res, err := onEvent(ev)
			if err != nil {
				return nil, err
			}
			return json.Marshal(res)
		}
	}
	return c.callJSON(ServiceEditor, MethodEditorOpenPrompt, req, cb, nil)
}

// SetDiagnostics publishes or clears diagnostics for a document path from this plugin.
func (c *Client) SetDiagnostics(req SetDiagnosticsRequest) (Handle, error) {
	return c.callJSON(ServiceEditor, MethodEditorSetDiagnostics, req, nil, nil)
}

// OpenLocation opens a file in the editor and jumps to the requested zero-based line and column.
func (c *Client) OpenLocation(req OpenLocationRequest) (OpenLocationResponse, error) {
	var resp OpenLocationResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorOpenLocation, req, nil, &resp)
	return resp, err
}

// ShowLocations opens a single target location or presents the native multi-location chooser.
func (c *Client) ShowLocations(req ShowLocationsRequest) (ShowLocationsResponse, error) {
	var resp ShowLocationsResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorShowLocations, req, nil, &resp)
	return resp, err
}

// SetGutterMarkers publishes or clears line-level gutter icon markers for a document path.
// The optional onClick callback receives clicks for markers handled by the plugin; the returned
// Handle automatically clears the marker set when the plugin deactivates.
func (c *Client) SetGutterMarkers(req SetGutterMarkersRequest, onClick func(GutterMarkerClickEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onClick != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev GutterMarkerClickEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onClick(ev)
		}
	}
	return c.callJSON(ServiceEditor, MethodEditorSetGutterMarkers, req, cb, nil)
}

// OpenVirtualDocument opens a virtual or scratch document in the native editor.
func (c *Client) OpenVirtualDocument(req OpenVirtualDocumentRequest) (OpenVirtualDocumentResponse, error) {
	var resp OpenVirtualDocumentResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorOpenVirtualDocument, req, nil, &resp)
	return resp, err
}

// GetDocument retrieves a snapshot of an open editor document by document ID or path.
func (c *Client) GetDocument(req GetDocumentRequest) (GetDocumentResponse, error) {
	var resp GetDocumentResponse
	_, err := c.callJSON(ServiceEditor, MethodEditorGetDocument, req, nil, &resp)
	return resp, err
}

// SetEditorToolbar mounts a declarative header toolbar strip above matching editor
// buffers. The returned Handle automatically detaches the toolbar on deactivation.
func (c *Client) SetEditorToolbar(req SetEditorToolbarRequest, onEvent func(ViewEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev ViewEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onEvent(ev)
		}
	}
	return c.callJSON(ServiceEditor, MethodEditorSetToolbar, req, cb, nil)
}
