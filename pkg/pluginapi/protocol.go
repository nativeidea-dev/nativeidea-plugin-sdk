// Package pluginapi defines the stable, versioned JSON wire protocol and typed
// Go SDK for authoring NativeIDEA native plugins over NSGo's nativeext v1 C-ABI.
//
// This package has zero cgo dependencies so both the NativeIDEA host
// (CGO_ENABLED=0) and plugin authors can share the exact same request,
// response, and declarative view types.
package pluginapi

import (
	"encoding/json"
	"fmt"
)

// Versioned host service identifiers exposed via nativeext.Host.RegisterService.
// Host services stay general-purpose and domain-agnostic so plugins can compose
// rich native UI, virtual editors, secrets, and tunnels without baking
// domain-specific APIs into the core IDE surface.
const (
	ServiceActions       = "nativeidea.actions.v1"
	ServiceViews         = "nativeidea.views.v1"
	ServiceThemes        = "nativeidea.themes.v1"
	ServiceSettings      = "nativeidea.settings.v1"
	ServiceNotifications = "nativeidea.notifications.v1"
	ServiceEditor        = "nativeidea.editor.v1"
	ServiceProjectView   = "nativeidea.projectview.v1"
	ServiceVCS           = "nativeidea.vcs.v1"
	ServiceTasks         = "nativeidea.tasks.v1"
	ServiceLanguages     = "nativeidea.languages.v1"
	ServiceUI            = "nativeidea.ui.v1"
	ServiceSecrets       = "nativeidea.secrets.v1"
	ServiceSSH           = "nativeidea.ssh.v1"
	ServiceDatabase      = "nativeidea.database.v1"
)

// Method names for each versioned host service.
const (
	MethodActionRegister = "register"
	MethodActionHas      = "hasAction"

	MethodViewRegisterToolWindow = "registerToolWindow"
	MethodViewUpdateToolWindow   = "updateToolWindow"
	MethodViewShowToolWindow     = "showToolWindow"
	MethodViewSetStatusBarItem   = "setStatusBarItem"
	MethodViewUpdateDataTable    = "updateDataTable"
	MethodViewOpenEditorTab      = "openEditorTab"
	MethodViewUpdateEditorTab    = "updateEditorTab"
	MethodViewCloseEditorTab     = "closeEditorTab"

	MethodThemeRegisterUI       = "registerUITheme"
	MethodThemeRegisterFileIcon = "registerFileIconTheme"

	MethodSettingsRegisterPage = "registerPage"
	MethodSettingsGet          = "get"
	MethodSettingsSet          = "set"

	MethodNotificationShowBalloon = "showBalloon"

	MethodEditorRegisterKeyInterceptor = "registerKeyInterceptor"
	MethodEditorSetKeyInterceptorMode  = "setKeyInterceptorMode"
	MethodEditorActiveDocument         = "activeDocument"
	MethodEditorApplyEdit              = "applyEdit"
	MethodEditorSetSelection           = "setSelection"
	MethodEditorSetCaretShape          = "setCaretShape"
	MethodEditorSetHighlights          = "setHighlights"
	MethodEditorExecuteAction          = "executeAction"
	MethodEditorDocumentCommand        = "documentCommand"
	MethodEditorClipboard              = "clipboard"
	MethodEditorOpenPrompt             = "openPrompt"
	MethodEditorSetDiagnostics         = "setDiagnostics"
	MethodEditorOpenLocation           = "openLocation"
	MethodEditorShowLocations          = "showLocations"
	MethodEditorSetGutterMarkers       = "setGutterMarkers"
	MethodEditorOpenVirtualDocument    = "openVirtualDocument"
	MethodEditorGetDocument            = "getDocument"
	MethodEditorSetToolbar             = "setEditorToolbar"
)

// View node types supported by nativeidea.views.v1.
const (
	NodeColumn    = "column"
	NodeRow       = "row"
	NodeHeading   = "heading"
	NodeText      = "text"
	NodeList      = "list"
	NodeTree      = "tree"
	NodeButton    = "button"
	NodeKV        = "kv"
	NodeBadge     = "badge"
	NodeDivider   = "divider"
	NodeDataTable = "datatable"
	NodeTabs      = "tabs"
	NodeSplit     = "split"
	NodeToolbar   = "toolbar"
	NodeInput     = "input"
	NodeSelect    = "select"
	NodeCheckbox  = "checkbox"
	NodeCode      = "code"
	NodeSpinner   = "spinner"
	NodeProgress  = "progress"
)

// Dock slot identifiers for plugin tool windows.
const (
	SlotLeftTop     = "left_top"
	SlotLeftBottom  = "left_bottom"
	SlotRightTop    = "right_top"
	SlotRightBottom = "right_bottom"
	SlotBottomLeft  = "bottom_left"
	SlotBottomRight = "bottom_right"
)

// Settings field types supported by nativeidea.settings.v1 and nativeidea.ui.v1.
const (
	FieldBool       = "bool"
	FieldString     = "string"
	FieldNumber     = "number"
	FieldSelect     = "select"
	FieldPassword   = "password"
	FieldFilePath   = "file"
	FieldDirPath    = "directory"
	FieldMultiline  = "multiline"
	FieldColor      = "color"
	FieldSlider     = "slider"
	FieldStringList = "string_list"
)

// Notification severities supported by nativeidea.notifications.v1.
const (
	SeverityInfo    = "info"
	SeveritySuccess = "success"
	SeverityWarning = "warning"
	SeverityError   = "error"
)

// InitConfig is the JSON configuration payload passed to a plugin's nativeext
// Initialize entrypoint. DataDir and CacheDir are host-provisioned,
// plugin-scoped directories for persistent plugin data and disposable caches.
type InitConfig struct {
	PluginID string `json:"plugin_id"`
	Version  string `json:"version"`
	StageDir string `json:"stage_dir,omitempty"`
	DataDir  string `json:"data_dir,omitempty"`
	CacheDir string `json:"cache_dir,omitempty"`
}

// RegisterActionRequest registers a workbench action backed by a native callback.
type RegisterActionRequest struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Menu            string   `json:"menu,omitempty"`
	Shortcut        string   `json:"shortcut,omitempty"`
	Keywords        []string `json:"keywords,omitempty"`
	Description     string   `json:"description,omitempty"`
	RequiresProject bool     `json:"requires_project,omitempty"`
	EditorOnly      bool     `json:"editor_only,omitempty"`
}

// HasActionRequest checks whether an action with the given ID is registered.
type HasActionRequest struct {
	ID string `json:"id"`
}

// HasActionResponse reports whether the requested action ID is registered.
type HasActionResponse struct {
	Exists bool `json:"exists"`
}

// ActionInvokeEvent is delivered to an action callback when the user triggers
// the action via keyboard shortcut, Find Action, menu, or structured inter-plugin invocation.
type ActionInvokeEvent struct {
	ActionID    string          `json:"action_id"`
	ProjectPath string          `json:"project_path,omitempty"`
	ActiveFile  string          `json:"active_file,omitempty"`
	Args        json.RawMessage `json:"args,omitempty"`
}

// ActionInvokeResult is the optional JSON payload returned by an action callback.
type ActionInvokeResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// ViewNode describes a single node in a declarative native NSGo UI tree.
// NativeIDEA renders every node using native Islands Light/Dark components.
type ViewNode struct {
	ID            string            `json:"id,omitempty"`
	Type          string            `json:"type"`
	Text          string            `json:"text,omitempty"`
	Subtitle      string            `json:"subtitle,omitempty"`
	Variant       string            `json:"variant,omitempty"`
	ActionID      string            `json:"action_id,omitempty"`
	Payload       string            `json:"payload,omitempty"`
	Key           string            `json:"key,omitempty"`
	Value         string            `json:"value,omitempty"`
	Disabled      bool              `json:"disabled,omitempty"`
	Items         []ViewListItem    `json:"items,omitempty"`
	Children      []ViewNode        `json:"children,omitempty"`
	Table         *ViewDataTable    `json:"table,omitempty"`
	ActiveTab     string            `json:"active_tab,omitempty"`
	Tabs          []ViewTab         `json:"tabs,omitempty"`
	Direction     string            `json:"direction,omitempty"`
	Ratio         float64           `json:"ratio,omitempty"`
	First         *ViewNode         `json:"first,omitempty"`
	Second        *ViewNode         `json:"second,omitempty"`
	ToolbarItems  []ViewToolbarItem `json:"toolbar_items,omitempty"`
	Placeholder   string            `json:"placeholder,omitempty"`
	ReadOnly      bool              `json:"read_only,omitempty"`
	SubmitOnEnter bool              `json:"submit_on_enter,omitempty"`
	Options       []string          `json:"options,omitempty"`
	Label         string            `json:"label,omitempty"`
	Checked       bool              `json:"checked,omitempty"`
	Language      string            `json:"language,omitempty"`
	MaxLines      int               `json:"max_lines,omitempty"`
	Progress      float64           `json:"progress,omitempty"`
	Indeterminate bool              `json:"indeterminate,omitempty"`
}

// ViewListItem represents an item in a declarative list or tree ViewNode.
// Monochrome IconSVG payloads should use currentColor so they adapt automatically
// to Islands Light/Dark themes.
type ViewListItem struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Subtitle    string         `json:"subtitle,omitempty"`
	Badge       string         `json:"badge,omitempty"`
	Icon        string         `json:"icon,omitempty"`
	IconSVG     string         `json:"icon_svg,omitempty"`
	StatusDot   string         `json:"status_dot,omitempty"` // "connected", "error", "readonly", "idle"
	ActionID    string         `json:"action_id,omitempty"`
	Payload     string         `json:"payload,omitempty"`
	HasChildren bool           `json:"has_children,omitempty"`
	Expanded    bool           `json:"expanded,omitempty"`
	Selected    bool           `json:"selected,omitempty"`
	ContextMenu []ViewMenuItem `json:"context_menu,omitempty"`
	Children    []ViewListItem `json:"children,omitempty"`
}

// RegisterToolWindowRequest mounts a plugin tool window in the workbench dock.
// Monochrome IconSVG payloads should use currentColor to adapt to Light/Dark
// themes; set IconSVGDark only when a distinct dark-theme variant is needed.
type RegisterToolWindowRequest struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Slot        string            `json:"slot,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	IconSVG     string            `json:"icon_svg,omitempty"`
	IconSVGDark string            `json:"icon_svg_dark,omitempty"`
	LayoutMode  string            `json:"layout_mode,omitempty"` // "scroll" (default) or "fill"
	Toolbar     []ViewToolbarItem `json:"toolbar,omitempty"`
	Root        ViewNode          `json:"root"`
}

// UpdateToolWindowRequest replaces the declarative view tree of an existing
// tool window owned by the calling plugin.
//
// Toolbar update semantics:
//   - Non-empty Toolbar replaces the existing toolbar.
//   - Empty Toolbar with UpdateToolbar == false leaves the existing toolbar unchanged.
//   - Empty Toolbar with UpdateToolbar == true explicitly clears the toolbar.
//
// Monochrome IconSVG payloads should use currentColor to adapt to Light/Dark
// themes; set IconSVGDark only when a distinct dark-theme variant is needed.
type UpdateToolWindowRequest struct {
	ID            string            `json:"id"`
	Title         string            `json:"title,omitempty"`
	IconSVG       string            `json:"icon_svg,omitempty"`
	IconSVGDark   string            `json:"icon_svg_dark,omitempty"`
	LayoutMode    string            `json:"layout_mode,omitempty"` // "scroll" (default) or "fill"
	Toolbar       []ViewToolbarItem `json:"toolbar,omitempty"`
	UpdateToolbar bool              `json:"update_toolbar,omitempty"`
	Root          ViewNode          `json:"root"`
}

// ShowToolWindowRequest displays (and optionally focuses) a plugin tool window.
type ShowToolWindowRequest struct {
	ID    string `json:"id"`
	Focus bool   `json:"focus,omitempty"`
}

// ViewEvent is delivered to a tool window, custom editor tab, or editor toolbar
// callback when the user interacts with declarative UI nodes.
//
// Context menu semantics (EventType == ViewEventContextMenu):
//   - Tree / list items: NodeID identifies the tree/list node, ItemID identifies
//     the right-clicked item, and MenuItemID identifies the selected ViewMenuItem.ID.
//   - DataTable: NodeID identifies the table node, Row/Column/SelectedRows identify
//     the target cell/rows, and MenuItemID identifies the selected ViewMenuItem.ID.
type ViewEvent struct {
	ToolWindowID string `json:"tool_window_id,omitempty"`
	EditorTabID  string `json:"editor_tab_id,omitempty"`
	DocumentID   string `json:"document_id,omitempty"`
	NodeID       string `json:"node_id,omitempty"`
	ItemID       string `json:"item_id,omitempty"`
	MenuItemID   string `json:"menu_item_id,omitempty"`
	EventType    string `json:"event_type"`
	ActionID     string `json:"action_id,omitempty"`
	Payload      string `json:"payload,omitempty"`
	Value        string `json:"value,omitempty"`
	BoolValue    bool   `json:"bool_value,omitempty"`
	ColumnKey    string `json:"column_key,omitempty"`
	Descending   bool   `json:"descending,omitempty"`
	Row          *int   `json:"row,omitempty"`
	Column       *int   `json:"column,omitempty"`
	SelectedRows []int  `json:"selected_rows,omitempty"`
	SetNull      bool   `json:"set_null,omitempty"`
	TabID        string `json:"tab_id,omitempty"`
}

// SetStatusBarItemRequest registers or updates a status bar widget owned by the
// calling plugin. Its bound handle automatically removes it on deactivation.
type SetStatusBarItemRequest struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Tooltip  string `json:"tooltip,omitempty"`
	ActionID string `json:"action_id,omitempty"`
}

// RegisterUIThemeRequest registers a runtime UI theme into Settings › Appearance.
// Either ThemeJSON (standard IntelliJ .theme.json) or Colors (Islands role map)
// may be supplied.
type RegisterUIThemeRequest struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Dark      bool              `json:"dark,omitempty"`
	ThemeJSON string            `json:"theme_json,omitempty"`
	Colors    map[string]string `json:"colors,omitempty"`
}

// RegisterFileIconThemeRequest registers a runtime file icon theme into
// Settings › Appearance. Either PackageJSON/ArchiveBase64 or simple SVG maps
// (DefaultFileSVG, DefaultFolderSVG, ByExtension, ByName, ByFolder) may be used.
type RegisterFileIconThemeRequest struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	ArchiveBase64    string            `json:"archive_base64,omitempty"`
	ArchiveName      string            `json:"archive_name,omitempty"`
	DefaultFileSVG   string            `json:"default_file_svg,omitempty"`
	DefaultFolderSVG string            `json:"default_folder_svg,omitempty"`
	ByExtension      map[string]string `json:"by_extension,omitempty"`
	ByName           map[string]string `json:"by_name,omitempty"`
	ByFolder         map[string]string `json:"by_folder,omitempty"`
	DarkByExtension  map[string]string `json:"dark_by_extension,omitempty"`
	DarkByName       map[string]string `json:"dark_by_name,omitempty"`
}

// SettingsField declares one typed control on a declarative plugin settings page.
type SettingsField struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"` // "bool", "string", "number", "select", "password", "file", "directory", "multiline", "color", "slider", "string_list"
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Section     string   `json:"section,omitempty"`
	Default     any      `json:"default,omitempty"`
	Options     []string `json:"options,omitempty"`
	Min         float64  `json:"min,omitempty"`
	Max         float64  `json:"max,omitempty"`
	Step        float64  `json:"step,omitempty"`
}

// RegisterSettingsPageRequest mounts a declarative settings page under
// Settings › Plugins in the NativeIDEA Settings tree.
type RegisterSettingsPageRequest struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Fields      []SettingsField `json:"fields"`
}

// GetSettingRequest reads a scoped preference for the calling plugin.
type GetSettingRequest struct {
	Key string `json:"key"`
}

// GetSettingResponse returns a scoped preference value.
type GetSettingResponse struct {
	Found bool `json:"found"`
	Value any  `json:"value,omitempty"`
}

// SetSettingRequest persists a scoped preference for the calling plugin.
type SetSettingRequest struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

// ShowBalloonRequest displays a bottom-right notification balloon in the workbench.
type ShowBalloonRequest struct {
	Title       string `json:"title"`
	Body        string `json:"body,omitempty"`
	Severity    string `json:"severity,omitempty"` // "info", "success", "warning", "error"
	ActionLabel string `json:"action_label,omitempty"`
	ActionID    string `json:"action_id,omitempty"`
}

// Handle is an opaque resource handle returned by the NativeIDEA host.
type Handle uint64

// CallbackHandler handles host-to-plugin invocations (such as action runs or
// declarative tool-window button clicks).
type CallbackHandler func(input []byte) ([]byte, error)

// ServiceCaller abstracts the host->invoke_host call across c-shared or test transports.
type ServiceCaller interface {
	InvokeHost(service, method string, payload []byte, cb CallbackHandler) (Handle, []byte, error)
}

// Client provides typed access to all NativeIDEA v1 host services.
type Client struct {
	caller ServiceCaller
}

// NewClient wraps a ServiceCaller with typed NativeIDEA v1 service methods.
func NewClient(caller ServiceCaller) *Client {
	return &Client{caller: caller}
}

func (c *Client) callJSON(service, method string, req any, cb CallbackHandler, resp any) (Handle, error) {
	if c == nil || c.caller == nil {
		return 0, fmt.Errorf("pluginapi: nil service caller")
	}
	var payload []byte
	if req != nil {
		var err error
		payload, err = json.Marshal(req)
		if err != nil {
			return 0, fmt.Errorf("pluginapi: encode %s.%s: %w", service, method, err)
		}
	}
	h, out, err := c.caller.InvokeHost(service, method, payload, cb)
	if err != nil {
		return 0, err
	}
	if resp != nil && len(out) > 0 {
		if err := json.Unmarshal(out, resp); err != nil {
			return h, fmt.Errorf("pluginapi: decode %s.%s response: %w", service, method, err)
		}
	}
	return h, nil
}

// RegisterAction registers a command in Find Action, menus, and Keymap.
func (c *Client) RegisterAction(req RegisterActionRequest, handler func(ActionInvokeEvent) (ActionInvokeResult, error)) (Handle, error) {
	var cb CallbackHandler
	if handler != nil {
		cb = func(input []byte) ([]byte, error) {
			var ev ActionInvokeEvent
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
	return c.callJSON(ServiceActions, MethodActionRegister, req, cb, nil)
}

// HasAction reports whether a workbench or plugin action with the given ID is registered.
func (c *Client) HasAction(id string) (HasActionResponse, error) {
	var resp HasActionResponse
	_, err := c.callJSON(ServiceActions, MethodActionHas, HasActionRequest{ID: id}, nil, &resp)
	return resp, err
}

// RegisterToolWindow registers an interactive declarative native tool window.
func (c *Client) RegisterToolWindow(req RegisterToolWindowRequest, onEvent func(ViewEvent) error) (Handle, error) {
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
	return c.callJSON(ServiceViews, MethodViewRegisterToolWindow, req, cb, nil)
}

// UpdateToolWindow replaces the view tree of an existing tool window.
func (c *Client) UpdateToolWindow(req UpdateToolWindowRequest) error {
	_, err := c.callJSON(ServiceViews, MethodViewUpdateToolWindow, req, nil, nil)
	return err
}

// ShowToolWindow opens (and optionally focuses) a registered tool window.
func (c *Client) ShowToolWindow(id string, focus bool) error {
	_, err := c.callJSON(ServiceViews, MethodViewShowToolWindow, ShowToolWindowRequest{ID: id, Focus: focus}, nil, nil)
	return err
}

// SetStatusBarItem registers or updates a status bar item.
func (c *Client) SetStatusBarItem(req SetStatusBarItemRequest) (Handle, error) {
	return c.callJSON(ServiceViews, MethodViewSetStatusBarItem, req, nil, nil)
}

// RegisterUITheme registers a runtime UI theme into Settings › Appearance.
func (c *Client) RegisterUITheme(req RegisterUIThemeRequest) (Handle, error) {
	return c.callJSON(ServiceThemes, MethodThemeRegisterUI, req, nil, nil)
}

// RegisterFileIconTheme registers a runtime file icon theme into Settings › Appearance.
func (c *Client) RegisterFileIconTheme(req RegisterFileIconThemeRequest) (Handle, error) {
	return c.callJSON(ServiceThemes, MethodThemeRegisterFileIcon, req, nil, nil)
}

// RegisterSettingsPage mounts a declarative schema settings page under Settings › Plugins.
func (c *Client) RegisterSettingsPage(req RegisterSettingsPageRequest) (Handle, error) {
	return c.callJSON(ServiceSettings, MethodSettingsRegisterPage, req, nil, nil)
}

// GetSetting reads a scoped plugin setting value.
func (c *Client) GetSetting(key string) (GetSettingResponse, error) {
	var resp GetSettingResponse
	_, err := c.callJSON(ServiceSettings, MethodSettingsGet, GetSettingRequest{Key: key}, nil, &resp)
	return resp, err
}

// SetSetting writes a scoped plugin setting value.
func (c *Client) SetSetting(key string, value any) error {
	_, err := c.callJSON(ServiceSettings, MethodSettingsSet, SetSettingRequest{Key: key, Value: value}, nil, nil)
	return err
}

// ShowBalloon displays a bottom-right workbench notification balloon.
func (c *Client) ShowBalloon(req ShowBalloonRequest) error {
	_, err := c.callJSON(ServiceNotifications, MethodNotificationShowBalloon, req, nil, nil)
	return err
}
