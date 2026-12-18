package pluginapi

import "encoding/json"

// Method names for v1.x expanded host services:
// nativeidea.projectview.v1, nativeidea.vcs.v1, nativeidea.tasks.v1,
// nativeidea.languages.v1, and nativeidea.ui.v1.
const (
	// nativeidea.projectview.v1
	MethodProjectViewRegisterPane = "registerPane"
	MethodProjectViewUpdatePane   = "updatePane"
	MethodProjectViewRefreshPane  = "refreshPane"

	// nativeidea.vcs.v1
	MethodVCSRegisterBranchMenuCommand = "registerBranchMenuCommand"
	MethodVCSListBranches              = "listBranches"

	// nativeidea.tasks.v1
	MethodTasksSubscribeRunLifecycle = "subscribeRunLifecycle"
	MethodTasksRegisterBuildHook     = "registerBuildHook"

	// nativeidea.languages.v1
	MethodLanguagesRegisterRenameProvider            = "registerRenameProvider"
	MethodLanguagesRegisterCompletionResolveProvider = "registerCompletionResolveProvider"

	// nativeidea.ui.v1
	MethodUISetTimer            = "setTimer"
	MethodUICancelTimer         = "cancelTimer"
	MethodUIShowModalDialog     = "showModalDialog"
	MethodUIRegisterSettingsForm = "registerSettingsForm"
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

// RenameProviderResponse returns workspace file edits computed by the plugin rename provider.
type RenameProviderResponse struct {
	Handled bool                          `json:"handled"`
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
type ModalDialogButton struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Primary bool   `json:"primary,omitempty"`
	Danger  bool   `json:"danger,omitempty"`
}

// ShowModalDialogRequest displays a native modal dialog in the workbench.
type ShowModalDialogRequest struct {
	ID      string              `json:"id"`
	Title   string              `json:"title"`
	Message string              `json:"message,omitempty"`
	Width   int                 `json:"width,omitempty"`
	Fields  []SettingsField     `json:"fields,omitempty"`
	Buttons []ModalDialogButton `json:"buttons,omitempty"`
}

// ModalDialogResult is delivered to the dialog callback when the user clicks a button or cancels.
type ModalDialogResult struct {
	DialogID  string         `json:"dialog_id"`
	ButtonID  string         `json:"button_id,omitempty"`
	Cancelled bool           `json:"cancelled,omitempty"`
	Values    map[string]any `json:"values,omitempty"`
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

func (c *Client) RegisterSettingsForm(req RegisterSettingsPageRequest) (Handle, error) {
	return c.callJSON(ServiceUI, MethodUIRegisterSettingsForm, req, nil, nil)
}
