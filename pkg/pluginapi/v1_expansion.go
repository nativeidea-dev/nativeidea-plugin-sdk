package pluginapi

import "encoding/json"

// Method names for v1.x expanded host services:
// nativeidea.projectview.v1, nativeidea.vcs.v1, nativeidea.tasks.v1,
// nativeidea.languages.v1, and nativeidea.ui.v1.
const (
	// nativeidea.projectview.v1
	MethodProjectViewRegisterPane         = "registerPane"
	MethodProjectViewUpdatePane           = "updatePane"
	MethodProjectViewRefreshPane          = "refreshPane"
	MethodProjectViewSetFileIconOverrides = "setFileIconOverrides"

	// nativeidea.vcs.v1
	MethodVCSRegisterBranchMenuCommand = "registerBranchMenuCommand"
	MethodVCSListBranches              = "listBranches"

	// nativeidea.tasks.v1
	MethodTasksSubscribeRunLifecycle = "subscribeRunLifecycle"
	MethodTasksSubscribeRunOutput    = "subscribeRunOutput"
	MethodTasksRegisterBuildHook     = "registerBuildHook"

	// nativeidea.languages.v1
	MethodLanguagesRegisterRenameProvider            = "registerRenameProvider"
	MethodLanguagesRegisterCompletionResolveProvider = "registerCompletionResolveProvider"
	MethodLanguagesRegisterDefinitionProvider        = "registerDefinitionProvider"
	MethodLanguagesRegisterCompletionProvider        = "registerCompletionProvider"
	MethodLanguagesRegisterCodeActionProvider        = "registerCodeActionProvider"
	MethodLanguagesRegisterHoverProvider             = "registerHoverProvider"
	MethodLanguagesRegisterFormattingProvider        = "registerFormattingProvider"

	// nativeidea.ui.v1
	MethodUISetTimer              = "setTimer"
	MethodUICancelTimer           = "cancelTimer"
	MethodUIShowModalDialog       = "showModalDialog"
	MethodUIUpdateModalDialog     = "updateModalDialog"
	MethodUICloseModalDialog      = "closeModalDialog"
	MethodUIPickFiles             = "pickFiles"
	MethodUIChooseSaveDestination = "chooseSaveDestination"
	MethodUIRegisterSettingsForm  = "registerSettingsForm"
)

// --- nativeidea.projectview.v1 ---

// ProjectViewNode describes one tree node contributed by a custom Project View pane.
type ProjectViewNode struct {
	ID       string            `json:"id"`
	Label    string            `json:"label"`
	Subtitle string            `json:"subtitle,omitempty"`
	Icon     string            `json:"icon,omitempty"`
	FilePath string            `json:"file_path,omitempty"` // optional project-relative file to open on activate
	Disabled bool              `json:"disabled,omitempty"`
	Children []ProjectViewNode `json:"children,omitempty"`
}

// RegisterProjectViewPaneRequest mounts a custom view pane inside the Project tool window's view selector.
type RegisterProjectViewPaneRequest struct {
	ID    string            `json:"id"`
	Title string            `json:"title"`
	Icon  string            `json:"icon,omitempty"`
	Items []ProjectViewNode `json:"items,omitempty"`
}

// UpdateProjectViewPaneRequest replaces the tree items of an existing plugin Project View pane.
type UpdateProjectViewPaneRequest struct {
	ID    string            `json:"id"`
	Title string            `json:"title,omitempty"`
	Items []ProjectViewNode `json:"items"`
}

// RefreshProjectViewPaneRequest requests the host to re-render a custom Project View pane.
type RefreshProjectViewPaneRequest struct {
	ID string `json:"id"`
}

// ProjectViewEvent is delivered to a pane's callback when the user selects, activates, or expands a node.
type ProjectViewEvent struct {
	PaneID    string `json:"pane_id"`
	NodeID    string `json:"node_id"`
	EventType string `json:"event_type"` // "select", "activate", "expand"
}

// FileIconSVG defines a sanitized inline SVG file icon with an optional dark-theme variant.
type FileIconSVG struct {
	SVG     string `json:"svg"`
	SVGDark string `json:"svg_dark,omitempty"`
}

// FileIconOverridesRequest idempotently replaces (or clears when PathIcons is empty)
// custom file icon overrides owned by the calling plugin for a given namespace in the
// Project View. Icons maps plugin-defined icon keys to sanitized SVG definitions, and
// PathIcons maps project-relative file paths to keys in Icons. The returned Handle
// automatically removes the overrides when the plugin deactivates.
type FileIconOverridesRequest struct {
	Namespace string                 `json:"namespace"`
	Icons     map[string]FileIconSVG `json:"icons,omitempty"`
	PathIcons map[string]string      `json:"path_icons,omitempty"`
}

// --- nativeidea.vcs.v1 ---

// RegisterVCSBranchMenuCommandRequest adds a command to the Git branch context menu.
type RegisterVCSBranchMenuCommandRequest struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Icon       string `json:"icon,omitempty"`
	Group      string `json:"group,omitempty"`
	OnlyLocal  bool   `json:"only_local,omitempty"`
	OnlyRemote bool   `json:"only_remote,omitempty"`
	OnlyTags   bool   `json:"only_tags,omitempty"`
}

// VCSBranchMenuInvokeEvent is delivered when a user clicks a plugin branch menu command.
type VCSBranchMenuInvokeEvent struct {
	CommandID   string `json:"command_id"`
	BranchName  string `json:"branch_name"`
	FullName    string `json:"full_name"`
	Kind        string `json:"kind"` // "local", "remote", "tag"
	IsCurrent   bool   `json:"is_current"`
	ProjectPath string `json:"project_path,omitempty"`
}

// VCSBranchMenuInvokeResult is the optional result returned by a branch menu command callback.
type VCSBranchMenuInvokeResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// VCSBranchInfo describes a Git branch or tag returned by nativeidea.vcs.v1.listBranches.
type VCSBranchInfo struct {
	Name      string `json:"name"`
	FullName  string `json:"full_name"`
	Kind      string `json:"kind"` // "local", "remote", "tag"
	IsCurrent bool   `json:"is_current"`
}

// ListVCSBranchesResponse returns the active project's Git branches/tags.
type ListVCSBranchesResponse struct {
	ProjectPath string          `json:"project_path,omitempty"`
	Branches    []VCSBranchInfo `json:"branches"`
}

// --- nativeidea.tasks.v1 ---

// Stream names supported by nativeidea.tasks.v1 subscribeRunOutput.
const (
	RunOutputStreamStdout = "stdout"
	RunOutputStreamStderr = "stderr"
)

// SubscribeRunLifecycleRequest subscribes a plugin callback to Run/Build/Test lifecycle events.
type SubscribeRunLifecycleRequest struct {
	ConfigTypes []string `json:"config_types,omitempty"` // optional filter; empty = all
	BuildTools  []string `json:"build_tools,omitempty"`
}

// RunLifecycleEvent is delivered to subscribers on session start/finish/fail/stop.
type RunLifecycleEvent struct {
	Event      string `json:"event"` // "started", "succeeded", "failed", "stopped"
	SessionID  string `json:"session_id"`
	ConfigID   string `json:"config_id,omitempty"`
	ConfigName string `json:"config_name"`
	TypeID     string `json:"type_id,omitempty"`
	BuildTool  string `json:"build_tool,omitempty"`
	ExitCode   int    `json:"exit_code,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
	Error      string `json:"error,omitempty"`
}

// RunOutputSubscribeRequest subscribes a plugin callback to Run/Build/Test console output chunks.
// Leaving ConfigTypes or Streams empty subscribes to all configuration types or streams.
type RunOutputSubscribeRequest struct {
	ConfigTypes []string `json:"config_types,omitempty"`
	Streams     []string `json:"streams,omitempty"` // "stdout", "stderr"; empty = all
}

// RunOutputEvent is delivered to subscribers when a run session emits stdout or stderr output.
type RunOutputEvent struct {
	SessionID   string `json:"session_id"`
	ConfigName  string `json:"config_name,omitempty"`
	Stream      string `json:"stream"` // "stdout" or "stderr"
	Text        string `json:"text"`
	TimestampMS int64  `json:"timestamp_ms,omitempty"`
}

// RegisterBuildHookRequest registers a build SDK / artifact hook invoked before or after builds.
type RegisterBuildHookRequest struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Phase      string   `json:"phase"` // "pre_build", "post_build", "artifact"
	BuildTools []string `json:"build_tools,omitempty"`
	Languages  []string `json:"languages,omitempty"`
}

// BuildHookEvent is sent to a registered build hook callback.
type BuildHookEvent struct {
	HookID      string   `json:"hook_id"`
	Phase       string   `json:"phase"`
	ProjectPath string   `json:"project_path"`
	ConfigName  string   `json:"config_name"`
	BuildTool   string   `json:"build_tool,omitempty"`
	TypeID      string   `json:"type_id,omitempty"`
	Succeeded   bool     `json:"succeeded,omitempty"`
	Artifacts   []string `json:"artifacts,omitempty"`
}

// BuildHookResult lets a plugin contribute SDK environment variables, extra build args, or report artifacts.
type BuildHookResult struct {
	Env       map[string]string `json:"env,omitempty"`
	ExtraArgs []string          `json:"extra_args,omitempty"`
	Artifacts []string          `json:"artifacts,omitempty"`
	SDKPath   string            `json:"sdk_path,omitempty"`
	Message   string            `json:"message,omitempty"`
}

// --- nativeidea.languages.v1 ---

// RegisterRenameProviderRequest registers a custom symbol rename provider for one or more language IDs.
type RegisterRenameProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
}

// LanguageTextEdit represents a single text replacement in UTF-16 line/column coordinates.
type LanguageTextEdit struct {
	StartLine   int    `json:"start_line"`
	StartColumn int    `json:"start_column"`
	EndLine     int    `json:"end_line"`
	EndColumn   int    `json:"end_column"`
	NewText     string `json:"new_text"`
}

// RenameProviderRequest is delivered to a plugin rename provider callback.
type RenameProviderRequest struct {
	Path       string `json:"path"`
	LanguageID string `json:"language_id"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	NewName    string `json:"new_name"`
	Text       string `json:"text"`
}

// Rename modes supported by RenameProviderResponse.Mode.
const (
	RenameModeReplace = "replace"
	RenameModeAugment = "augment"
)

// Completion trigger kinds delivered in CompletionProviderRequest.TriggerKind.
const (
	CompletionTriggerInvoked   = "invoked"
	CompletionTriggerCharacter = "trigger_character"
	CompletionTriggerTyping    = "typing"
)

// Code action kinds supported by nativeidea.languages.v1 registerCodeActionProvider.
const (
	CodeActionKindQuickFix = "quickfix"
	CodeActionKindRefactor = "refactor"
	CodeActionKindSource   = "source"
)

// Code action callback phases delivered in CodeActionProviderRequest.Phase.
const (
	CodeActionPhaseProvide = "provide"
	CodeActionPhaseExecute = "execute"
)

// RenameProviderResponse returns workspace file edits computed by the plugin rename provider.
// Mode controls how the host combines Edits with built-in/LSP rename results:
// "replace" (default when omitted) replaces host rename edits, while "augment" merges
// plugin edits into the host's refactoring plan.
type RenameProviderResponse struct {
	Handled bool                          `json:"handled"`
	Mode    string                        `json:"mode,omitempty"`
	Edits   map[string][]LanguageTextEdit `json:"edits,omitempty"`
}

// RegisterCompletionResolveProviderRequest registers a custom completion item resolver for one or more languages.
type RegisterCompletionResolveProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
}

// CompletionResolveRequest is delivered to a plugin completion-resolve callback.
type CompletionResolveRequest struct {
	Path       string `json:"path"`
	LanguageID string `json:"language_id"`
	Label      string `json:"label"`
	Detail     string `json:"detail,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Data       string `json:"data,omitempty"`
}

// CompletionResolveResponse returns enriched metadata for a completion item.
type CompletionResolveResponse struct {
	Handled         bool               `json:"handled"`
	Detail          string             `json:"detail,omitempty"`
	Documentation   string             `json:"documentation,omitempty"`
	InsertText      string             `json:"insert_text,omitempty"`
	AdditionalEdits []LanguageTextEdit `json:"additional_edits,omitempty"`
}

// RegisterDefinitionProviderRequest registers a cross-file go-to-definition and Cmd+Click
// hover-link provider for one or more language IDs.
type RegisterDefinitionProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
	Priority  int      `json:"priority,omitempty"`
}

// DefinitionProviderRequest is delivered to a plugin definition provider callback.
type DefinitionProviderRequest struct {
	Path       string `json:"path"`
	LanguageID string `json:"language_id"`
	Version    uint64 `json:"version,omitempty"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Text       string `json:"text"`
	HoverOnly  bool   `json:"hover_only,omitempty"`
}

// DefinitionProviderResponse returns navigation targets resolved by a plugin definition provider.
type DefinitionProviderResponse struct {
	Handled     bool             `json:"handled"`
	SourceRange *EditorRange     `json:"source_range,omitempty"`
	Locations   []EditorLocation `json:"locations,omitempty"`
}

// RegisterCompletionProviderRequest registers an active completion provider for one or more
// language IDs and optional trigger characters.
type RegisterCompletionProviderRequest struct {
	ID                string   `json:"id"`
	Languages         []string `json:"languages"`
	TriggerCharacters []string `json:"trigger_characters,omitempty"`
}

// CompletionProviderRequest is delivered to a plugin completion provider callback.
type CompletionProviderRequest struct {
	Path        string `json:"path"`
	LanguageID  string `json:"language_id"`
	Version     uint64 `json:"version,omitempty"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Query       string `json:"query,omitempty"`
	TriggerKind string `json:"trigger_kind,omitempty"`
	TriggerChar string `json:"trigger_char,omitempty"`
	Text        string `json:"text"`
}

// CompletionItem represents a single completion suggestion contributed by a plugin.
type CompletionItem struct {
	Label           string             `json:"label"`
	Detail          string             `json:"detail,omitempty"`
	Documentation   string             `json:"documentation,omitempty"`
	Kind            string             `json:"kind,omitempty"`
	InsertText      string             `json:"insert_text,omitempty"`
	FilterText      string             `json:"filter_text,omitempty"`
	SortText        string             `json:"sort_text,omitempty"`
	ReplaceRange    *EditorRange       `json:"replace_range,omitempty"`
	AdditionalEdits []LanguageTextEdit `json:"additional_edits,omitempty"`
	Data            string             `json:"data,omitempty"`
}

// CompletionProviderResponse returns completion items contributed by a plugin.
type CompletionProviderResponse struct {
	Items        []CompletionItem `json:"items,omitempty"`
	IsIncomplete bool             `json:"is_incomplete,omitempty"`
}

// RegisterCodeActionProviderRequest registers a quick-fix / intention / refactor provider
// for one or more language IDs.
type RegisterCodeActionProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
	Kinds     []string `json:"kinds,omitempty"`
}

// CodeActionProviderRequest is delivered to a plugin code action provider callback.
// During Phase "provide" (default when empty), the plugin returns available CodeActions.
// During Phase "execute", the user selected an action carrying CommandPayload (or without a
// precomputed Edit), allowing the plugin to execute interactive workflows or return ExecuteEdit.
type CodeActionProviderRequest struct {
	Phase          string             `json:"phase,omitempty"`
	Path           string             `json:"path"`
	LanguageID     string             `json:"language_id"`
	Version        uint64             `json:"version,omitempty"`
	Range          EditorRange        `json:"range"`
	Text           string             `json:"text"`
	Diagnostics    []EditorDiagnostic `json:"diagnostics,omitempty"`
	ActionID       string             `json:"action_id,omitempty"`
	CommandPayload string             `json:"command_payload,omitempty"`
}

// CodeAction describes one quick-fix, intention, or refactor item shown in the editor menu.
type CodeAction struct {
	ID             string         `json:"id"`
	Title          string         `json:"title"`
	Kind           string         `json:"kind,omitempty"`
	Preferred      bool           `json:"preferred,omitempty"`
	Edit           *WorkspaceEdit `json:"edit,omitempty"`
	CommandPayload string         `json:"command_payload,omitempty"`
}

// CodeActionProviderResponse returns available code actions (during "provide") or an optional
// workspace edit and status message (during "execute").
type CodeActionProviderResponse struct {
	Actions     []CodeAction   `json:"actions,omitempty"`
	ExecuteEdit *WorkspaceEdit `json:"execute_edit,omitempty"`
	Message     string         `json:"message,omitempty"`
}

// RegisterHoverProviderRequest registers a hover tooltip provider for one or more language IDs.
type RegisterHoverProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
	Priority  int      `json:"priority,omitempty"`
}

// HoverProviderRequest is delivered to a plugin hover provider callback.
type HoverProviderRequest struct {
	Path       string `json:"path"`
	LanguageID string `json:"language_id"`
	Version    uint64 `json:"version,omitempty"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Text       string `json:"text"`
}

// HoverProviderResponse returns Markdown hover documentation and an optional highlight range.
type HoverProviderResponse struct {
	Handled  bool         `json:"handled"`
	Markdown string       `json:"markdown,omitempty"`
	Range    *EditorRange `json:"range,omitempty"`
}

// RegisterFormattingProviderRequest registers a document or range formatting provider
// for one or more language IDs.
type RegisterFormattingProviderRequest struct {
	ID        string   `json:"id"`
	Languages []string `json:"languages"`
	Priority  int      `json:"priority,omitempty"`
}

// FormattingProviderRequest is delivered to a plugin formatting provider callback.
// When Range is nil, the provider formats the entire document; otherwise it formats Range.
type FormattingProviderRequest struct {
	Path         string       `json:"path"`
	LanguageID   string       `json:"language_id"`
	Version      uint64       `json:"version,omitempty"`
	Text         string       `json:"text"`
	Range        *EditorRange `json:"range,omitempty"`
	TabSize      int          `json:"tab_size,omitempty"`
	InsertSpaces bool         `json:"insert_spaces,omitempty"`
}

// FormattingProviderResponse returns text edits computed by a plugin formatting provider.
type FormattingProviderResponse struct {
	Handled bool               `json:"handled"`
	Edits   []LanguageTextEdit `json:"edits,omitempty"`
}

// --- nativeidea.ui.v1 ---

// SetTimerRequest schedules a one-shot or repeating plugin timer owned by the host.
// All active timers are stopped and drained cleanly when the plugin deactivates.
type SetTimerRequest struct {
	ID       string `json:"id"`
	DelayMs  int    `json:"delay_ms"`
	Interval bool   `json:"interval,omitempty"`
}

// TimerTickEvent is delivered to the timer callback on each firing.
type TimerTickEvent struct {
	TimerID string `json:"timer_id"`
	Tick    int64  `json:"tick"`
}

// CancelTimerRequest stops and drains an active plugin timer by ID.
type CancelTimerRequest struct {
	ID string `json:"id"`
}

// ModalDialogButton declares one action button on a plugin modal popup dialog.
// When KeepOpen is true, clicking the button fires the ShowModalDialog callback
// with current field Values while keeping the dialog open and preserving its
// host handle (allowing follow-up UpdateModalDialog / CloseModalDialog calls).
// Clicking a non-KeepOpen button fires the callback and closes the dialog,
// releasing its handle even if the callback returns an error.
type ModalDialogButton struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Primary  bool   `json:"primary,omitempty"`
	Danger   bool   `json:"danger,omitempty"`
	KeepOpen bool   `json:"keep_open,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
}

// ModalDialogTab defines one tab inside a tabbed modal dialog.
// Body is strictly for read-only display nodes (such as NodeCode, NodeKV,
// NodeBadge, NodeText, NodeSpinner, or NodeProgress); interactive inputs must
// be declared in Fields and are delivered back in ModalDialogResult.Values.
type ModalDialogTab struct {
	ID     string          `json:"id"`
	Title  string          `json:"title"`
	Fields []SettingsField `json:"fields,omitempty"`
	Body   *ViewNode       `json:"body,omitempty"`
}

// ModalStatusBanner renders an inline feedback/loading banner inside a modal dialog.
type ModalStatusBanner struct {
	Severity string `json:"severity,omitempty"` // "info", "success", "warning", "error"
	Text     string `json:"text,omitempty"`
	Loading  bool   `json:"loading,omitempty"`
}

// ShowModalDialogRequest displays a native modal dialog in the workbench.
//
// Lifecycle & layout contract:
//   - ID uniquely identifies the dialog for UpdateModalDialog, CloseModalDialog,
//     and ModalDialogResult.DialogID.
//   - Clicking a KeepOpen button delivers ModalDialogResult (with current Values)
//     without closing the dialog or releasing its Handle.
//   - Clicking a non-KeepOpen button delivers ModalDialogResult, then closes the
//     dialog and releases its Handle even if the callback returns an error.
//   - User cancellation (Cancel button, Escape, or window close) delivers one
//     ModalDialogResult with Cancelled == true and then releases the Handle.
//   - Programmatic CloseModalDialog closes the dialog silently and releases its
//     Handle without firing an extra Cancelled == true callback.
//   - Body (and ModalDialogTab.Body) is strictly for read-only display nodes
//     (NodeCode, NodeKV, NodeBadge, NodeText, etc.); interactive user inputs
//     must be declared in Fields and returned via ModalDialogResult.Values.
type ShowModalDialogRequest struct {
	ID           string              `json:"id"`
	Title        string              `json:"title"`
	Message      string              `json:"message,omitempty"`
	Width        int                 `json:"width,omitempty"`
	Fields       []SettingsField     `json:"fields,omitempty"`
	Tabs         []ModalDialogTab    `json:"tabs,omitempty"`
	Body         *ViewNode           `json:"body,omitempty"`
	StatusBanner *ModalStatusBanner  `json:"status_banner,omitempty"`
	Buttons      []ModalDialogButton `json:"buttons,omitempty"`
}

// UpdateModalDialogRequest mutates an open stateful modal dialog in place,
// addressed by ShowModalDialogRequest.ID.
//
// Incremental update vs explicit clear semantics:
//   - StatusBanner != nil replaces the banner; StatusBanner == nil with
//     ClearStatusBanner == false leaves the existing banner unchanged;
//     ClearStatusBanner == true explicitly clears any active banner.
//   - Non-empty Tabs replaces tabs; empty Tabs with UpdateTabs == false leaves
//     existing tabs unchanged; empty Tabs with UpdateTabs == true clears tabs.
type UpdateModalDialogRequest struct {
	ID                string             `json:"id"`
	Title             string             `json:"title,omitempty"`
	StatusBanner      *ModalStatusBanner `json:"status_banner,omitempty"`
	ClearStatusBanner bool               `json:"clear_status_banner,omitempty"`
	FieldValues       map[string]any     `json:"field_values,omitempty"`
	FieldDisabled     map[string]bool    `json:"field_disabled,omitempty"`
	ButtonDisabled    map[string]bool    `json:"button_disabled,omitempty"`
	Tabs              []ModalDialogTab   `json:"tabs,omitempty"`
	UpdateTabs        bool               `json:"update_tabs,omitempty"`
	Body              *ViewNode          `json:"body,omitempty"`
}

// CloseModalDialogRequest programmatically closes an open modal dialog by ID.
// The host closes the dialog silently and releases its handle without emitting
// a Cancelled: true callback.
type CloseModalDialogRequest struct {
	ID string `json:"id"`
}

// ModalDialogResult is delivered to the dialog callback when the user clicks a
// button or cancels. DialogID echoes ShowModalDialogRequest.ID.
type ModalDialogResult struct {
	DialogID  string         `json:"dialog_id"`
	ButtonID  string         `json:"button_id,omitempty"`
	Cancelled bool           `json:"cancelled,omitempty"`
	Values    map[string]any `json:"values,omitempty"`
}

// FileDialogFilter restricts selectable file types in native open/save dialogs.
// Extensions must be bare extension names without a leading dot (for example
// "csv", "json", "sql" — not ".csv").
type FileDialogFilter struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions,omitempty"`
}

// PickFilesRequest presents a native OS file or directory chooser dialog.
// When StartDir is omitted, the host defaults to the active project root.
type PickFilesRequest struct {
	Title       string             `json:"title,omitempty"`
	Filters     []FileDialogFilter `json:"filters,omitempty"`
	Multiple    bool               `json:"multiple,omitempty"`
	Directories bool               `json:"directories,omitempty"`
	StartDir    string             `json:"start_dir,omitempty"`
}

// PickFilesResult is delivered to the pickFiles callback when the user confirms or cancels.
type PickFilesResult struct {
	Paths     []string `json:"paths,omitempty"`
	Cancelled bool     `json:"cancelled,omitempty"`
}

// ChooseSaveDestinationRequest presents a native OS save-file dialog.
// When StartDir is omitted, the host defaults to the active project root.
type ChooseSaveDestinationRequest struct {
	Title       string             `json:"title,omitempty"`
	DefaultName string             `json:"default_name,omitempty"`
	Filters     []FileDialogFilter `json:"filters,omitempty"`
	StartDir    string             `json:"start_dir,omitempty"`
}

// ChooseSaveDestinationResult is delivered to the chooseSaveDestination callback.
type ChooseSaveDestinationResult struct {
	Path      string `json:"path,omitempty"`
	Cancelled bool   `json:"cancelled,omitempty"`
}

// --- Typed Client SDK methods for v1.x expanded services ---

func (c *Client) RegisterProjectViewPane(req RegisterProjectViewPaneRequest, onEvent func(ProjectViewEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev ProjectViewEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onEvent(ev)
		}
	}
	return c.callJSON(ServiceProjectView, MethodProjectViewRegisterPane, req, cb, nil)
}

func (c *Client) UpdateProjectViewPane(req UpdateProjectViewPaneRequest) error {
	_, err := c.callJSON(ServiceProjectView, MethodProjectViewUpdatePane, req, nil, nil)
	return err
}

func (c *Client) RefreshProjectViewPane(id string) error {
	_, err := c.callJSON(ServiceProjectView, MethodProjectViewRefreshPane, RefreshProjectViewPaneRequest{ID: id}, nil, nil)
	return err
}

// SetFileIconOverrides idempotently sets or clears custom Project View file icons for a namespace.
// The returned Handle automatically removes the overrides when the plugin deactivates.
func (c *Client) SetFileIconOverrides(req FileIconOverridesRequest) (Handle, error) {
	return c.callJSON(ServiceProjectView, MethodProjectViewSetFileIconOverrides, req, nil, nil)
}

func (c *Client) RegisterVCSBranchMenuCommand(req RegisterVCSBranchMenuCommandRequest, handler func(VCSBranchMenuInvokeEvent) (VCSBranchMenuInvokeResult, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev VCSBranchMenuInvokeEvent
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
	return c.callJSON(ServiceVCS, MethodVCSRegisterBranchMenuCommand, req, cb, nil)
}

func (c *Client) ListVCSBranches() (ListVCSBranchesResponse, error) {
	var resp ListVCSBranchesResponse
	_, err := c.callJSON(ServiceVCS, MethodVCSListBranches, nil, nil, &resp)
	return resp, err
}

func (c *Client) SubscribeRunLifecycle(req SubscribeRunLifecycleRequest, onEvent func(RunLifecycleEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev RunLifecycleEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onEvent(ev)
		}
	}
	return c.callJSON(ServiceTasks, MethodTasksSubscribeRunLifecycle, req, cb, nil)
}

// SubscribeRunOutput subscribes a callback to Run/Build/Test console output chunks.
// The returned Handle automatically detaches the subscription when the plugin deactivates.
func (c *Client) SubscribeRunOutput(req RunOutputSubscribeRequest, onEvent func(RunOutputEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onEvent != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev RunOutputEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onEvent(ev)
		}
	}
	return c.callJSON(ServiceTasks, MethodTasksSubscribeRunOutput, req, cb, nil)
}

func (c *Client) RegisterBuildHook(req RegisterBuildHookRequest, handler func(BuildHookEvent) (BuildHookResult, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev BuildHookEvent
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
	return c.callJSON(ServiceTasks, MethodTasksRegisterBuildHook, req, cb, nil)
}

func (c *Client) RegisterRenameProvider(req RegisterRenameProviderRequest, handler func(RenameProviderRequest) (RenameProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev RenameProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterRenameProvider, req, cb, nil)
}

func (c *Client) RegisterCompletionResolveProvider(req RegisterCompletionResolveProviderRequest, handler func(CompletionResolveRequest) (CompletionResolveResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev CompletionResolveRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterCompletionResolveProvider, req, cb, nil)
}

// RegisterDefinitionProvider registers a go-to-definition and hover-link provider on nativeidea.languages.v1.
func (c *Client) RegisterDefinitionProvider(req RegisterDefinitionProviderRequest, handler func(DefinitionProviderRequest) (DefinitionProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev DefinitionProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterDefinitionProvider, req, cb, nil)
}

// RegisterCompletionProvider registers an active completion item provider on nativeidea.languages.v1.
func (c *Client) RegisterCompletionProvider(req RegisterCompletionProviderRequest, handler func(CompletionProviderRequest) (CompletionProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev CompletionProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterCompletionProvider, req, cb, nil)
}

// RegisterCodeActionProvider registers a quick-fix / intention / refactor provider on nativeidea.languages.v1.
func (c *Client) RegisterCodeActionProvider(req RegisterCodeActionProviderRequest, handler func(CodeActionProviderRequest) (CodeActionProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev CodeActionProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterCodeActionProvider, req, cb, nil)
}

// RegisterHoverProvider registers a hover tooltip provider on nativeidea.languages.v1.
func (c *Client) RegisterHoverProvider(req RegisterHoverProviderRequest, handler func(HoverProviderRequest) (HoverProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev HoverProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterHoverProvider, req, cb, nil)
}

// RegisterFormattingProvider registers a document or range formatting provider on nativeidea.languages.v1.
func (c *Client) RegisterFormattingProvider(req RegisterFormattingProviderRequest, handler func(FormattingProviderRequest) (FormattingProviderResponse, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev FormattingProviderRequest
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
	return c.callJSON(ServiceLanguages, MethodLanguagesRegisterFormattingProvider, req, cb, nil)
}

func (c *Client) SetTimer(req SetTimerRequest, onTick func(TimerTickEvent) error) (Handle, error) {
	var cb CallbackHandler
	if onTick != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev TimerTickEvent
			if len(input) > 0 {
				if err := json.Unmarshal(input, &ev); err != nil {
					return nil, err
				}
			}
			return nil, onTick(ev)
		}
	}
	return c.callJSON(ServiceUI, MethodUISetTimer, req, cb, nil)
}

func (c *Client) CancelTimer(id string) error {
	_, err := c.callJSON(ServiceUI, MethodUICancelTimer, CancelTimerRequest{ID: id}, nil, nil)
	return err
}

func (c *Client) ShowModalDialog(req ShowModalDialogRequest, onResult func(ModalDialogResult) error) (Handle, error) {
	var cb CallbackHandler
	if onResult != nil {
		cb = func(input []byte) ([]byte, error) {
			var res ModalDialogResult
			if len(input) > 0 {
				if err := json.Unmarshal(input, &res); err != nil {
					return nil, err
				}
			}
			return nil, onResult(res)
		}
	}
	return c.callJSON(ServiceUI, MethodUIShowModalDialog, req, cb, nil)
}

// UpdateModalDialog updates an open stateful modal dialog in place.
func (c *Client) UpdateModalDialog(req UpdateModalDialogRequest) error {
	_, err := c.callJSON(ServiceUI, MethodUIUpdateModalDialog, req, nil, nil)
	return err
}

// CloseModalDialog programmatically closes an open modal dialog by ID.
// The host closes the dialog silently and releases its handle without emitting
// a Cancelled: true callback.
func (c *Client) CloseModalDialog(id string) error {
	_, err := c.callJSON(ServiceUI, MethodUICloseModalDialog, CloseModalDialogRequest{ID: id}, nil, nil)
	return err
}

// PickFiles opens a native OS file or directory picker and delivers the result to onResult.
func (c *Client) PickFiles(req PickFilesRequest, onResult func(PickFilesResult) error) (Handle, error) {
	var cb CallbackHandler
	if onResult != nil {
		cb = func(input []byte) ([]byte, error) {
			var res PickFilesResult
			if len(input) > 0 {
				if err := json.Unmarshal(input, &res); err != nil {
					return nil, err
				}
			}
			return nil, onResult(res)
		}
	}
	return c.callJSON(ServiceUI, MethodUIPickFiles, req, cb, nil)
}

// ChooseSaveDestination opens a native OS save-file dialog and delivers the result to onResult.
func (c *Client) ChooseSaveDestination(req ChooseSaveDestinationRequest, onResult func(ChooseSaveDestinationResult) error) (Handle, error) {
	var cb CallbackHandler
	if onResult != nil {
		cb = func(input []byte) ([]byte, error) {
			var res ChooseSaveDestinationResult
			if len(input) > 0 {
				if err := json.Unmarshal(input, &res); err != nil {
					return nil, err
				}
			}
			return nil, onResult(res)
		}
	}
	return c.callJSON(ServiceUI, MethodUIChooseSaveDestination, req, cb, nil)
}

func (c *Client) RegisterSettingsForm(req RegisterSettingsPageRequest) (Handle, error) {
	return c.callJSON(ServiceUI, MethodUIRegisterSettingsForm, req, nil, nil)
}
