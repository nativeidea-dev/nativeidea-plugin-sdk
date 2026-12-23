package pluginapi

import "encoding/json"

// Layout modes for plugin tool windows and custom editor tabs.
const (
	LayoutModeScroll = "scroll"
	LayoutModeFill   = "fill"
)

// Surface kinds targeted by nativeidea.views.v1 updateDataTable.
const (
	SurfaceKindToolWindow = "tool_window"
	SurfaceKindEditorTab  = "editor_tab"
)

// Status indicator dots supported on ViewListItem.
const (
	StatusDotConnected = "connected"
	StatusDotError     = "error"
	StatusDotReadOnly  = "readonly"
	StatusDotIdle      = "idle"
)

// Column alignments supported by ViewTableColumn.
const (
	TableAlignLeft   = "left"
	TableAlignRight  = "right"
	TableAlignCenter = "center"
)

// Cell edit/validation states supported by ViewTableCell.
const (
	TableCellStateModified = "modified"
	TableCellStateInserted = "inserted"
	TableCellStateDeleted  = "deleted"
	TableCellStateError    = "error"
)

// Split orientations supported by NodeSplit.
const (
	SplitHorizontal = "horizontal"
	SplitVertical   = "vertical"
)

// Toolbar item kinds supported by ViewToolbarItem.
const (
	ToolbarItemButton    = "button"
	ToolbarItemToggle    = "toggle"
	ToolbarItemSelect    = "select"
	ToolbarItemInput     = "input"
	ToolbarItemBadge     = "badge"
	ToolbarItemSeparator = "separator"
	ToolbarItemSpacer    = "spacer"
)

// ViewEvent types delivered by nativeidea.views.v1 and editor toolbar callbacks.
const (
	ViewEventClick       = "click"
	ViewEventSelect      = "select"
	ViewEventActivate    = "activate"
	ViewEventExpand      = "expand"
	ViewEventCollapse    = "collapse"
	ViewEventContextMenu = "context_menu"
	ViewEventChange      = "change"
	ViewEventSubmit      = "submit"
	ViewEventSort        = "sort"
	ViewEventEditCell    = "edit_cell"
	ViewEventTabSelect   = "tab_select"
	ViewEventTabClose    = "tab_close"
	ViewEventLoadMore    = "load_more" // plugin incrementally fetches the next page starting at PageOffset + len(Rows)
	ViewEventCopy        = "copy"
	ViewEventToolbar     = "toolbar"
	ViewEventClosed      = "closed"
)

// ViewMenuItem describes a context menu entry attached to a tree/list item or DataTable.
type ViewMenuItem struct {
	ID        string `json:"id,omitempty"`
	Label     string `json:"label,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Danger    bool   `json:"danger,omitempty"`
	Disabled  bool   `json:"disabled,omitempty"`
	Separator bool   `json:"separator,omitempty"`
}

// ViewToolbarItem declares one control inside a tool window header, custom editor tab
// toolbar, NodeToolbar view node, or editor document header toolbar.
// Monochrome IconSVG payloads should use currentColor so they adapt automatically
// to Islands Light/Dark themes.
type ViewToolbarItem struct {
	ID          string   `json:"id,omitempty"`
	Kind        string   `json:"kind"` // "button", "toggle", "select", "input", "badge", "separator", "spacer"
	Label       string   `json:"label,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	IconSVG     string   `json:"icon_svg,omitempty"`
	Tooltip     string   `json:"tooltip,omitempty"`
	Value       string   `json:"value,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Options     []string `json:"options,omitempty"`
	Active      bool     `json:"active,omitempty"`
	Primary     bool     `json:"primary,omitempty"`
	Danger      bool     `json:"danger,omitempty"`
	Disabled    bool     `json:"disabled,omitempty"`
}

// ViewTableColumn defines one column header and behavior for a NodeDataTable.
type ViewTableColumn struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	TypeLabel string `json:"type_label,omitempty"`
	Width     int    `json:"width,omitempty"`
	Align     string `json:"align,omitempty"` // "left", "right", "center"
	Sortable  bool   `json:"sortable,omitempty"`
	Fixed     bool   `json:"fixed,omitempty"`
	Editable  bool   `json:"editable,omitempty"`
}

// ViewTableCell represents a single cell value and visual state inside a ViewDataTable.
type ViewTableCell struct {
	Value   string `json:"value,omitempty"`
	IsNull  bool   `json:"is_null,omitempty"`
	State   string `json:"state,omitempty"` // "", "modified", "inserted", "deleted", "error"
	Tooltip string `json:"tooltip,omitempty"`
}

// ViewTableSort indicates the active sort column and direction for a ViewDataTable.
type ViewTableSort struct {
	ColumnKey  string `json:"column_key"`
	Descending bool   `json:"descending,omitempty"`
}

// ViewDataTable describes a virtualized tabular grid rendered by NodeDataTable.
// When the user scrolls to the end and TotalRows exceeds PageOffset + len(Rows),
// the host emits ViewEventLoadMore so the plugin can fetch the next page starting
// at PageOffset + len(Rows) and push it via UpdateDataTable.
type ViewDataTable struct {
	Columns     []ViewTableColumn `json:"columns,omitempty"`
	Rows        [][]ViewTableCell `json:"rows,omitempty"`
	TotalRows   int               `json:"total_rows,omitempty"`
	PageOffset  int               `json:"page_offset,omitempty"`
	Sort        *ViewTableSort    `json:"sort,omitempty"`
	RowHeader   bool              `json:"row_header,omitempty"`
	CellSelect  bool              `json:"cell_select,omitempty"`
	MultiSelect bool              `json:"multi_select,omitempty"`
	Editable    bool              `json:"editable,omitempty"`
	Loading     bool              `json:"loading,omitempty"`
	EmptyText   string            `json:"empty_text,omitempty"`
	ContextMenu []ViewMenuItem    `json:"context_menu,omitempty"`
}

// ViewTab defines one tab page inside a NodeTabs container.
type ViewTab struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Badge     string   `json:"badge,omitempty"`
	Closeable bool     `json:"closeable,omitempty"`
	Root      ViewNode `json:"root"`
}

// UpdateDataTableRequest incrementally replaces the table payload of a specific
// NodeDataTable inside a tool window or custom editor tab without rebuilding the
// surrounding view tree.
type UpdateDataTableRequest struct {
	SurfaceKind string        `json:"surface_kind"` // "tool_window" or "editor_tab"
	SurfaceID   string        `json:"surface_id"`
	NodeID      string        `json:"node_id"`
	Table       ViewDataTable `json:"table"`
}

// OpenEditorTabRequest opens (or reveals and updates) a plugin-owned custom
// editor tab rendered with declarative ViewNode trees.
// Monochrome IconSVG payloads should use currentColor to adapt to Light/Dark
// themes; set IconSVGDark only when a distinct dark-theme variant is needed.
type OpenEditorTabRequest struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Subtitle    string            `json:"subtitle,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	IconSVG     string            `json:"icon_svg,omitempty"`
	IconSVGDark string            `json:"icon_svg_dark,omitempty"`
	Dirty       bool              `json:"dirty,omitempty"`
	LayoutMode  string            `json:"layout_mode,omitempty"` // "scroll" (default) or "fill"
	Toolbar     []ViewToolbarItem `json:"toolbar,omitempty"`
	Root        ViewNode          `json:"root"`
	Focus       bool              `json:"focus,omitempty"`
}

// OpenEditorTabResponse reports the opened custom editor tab identifier and its
// host-bound resource handle (which automatically closes the tab on deactivation).
type OpenEditorTabResponse struct {
	ID     string `json:"id"`
	Handle Handle `json:"handle,omitempty"`
}

// UpdateEditorTabRequest updates metadata, icon, toolbar, or declarative root
// tree of an existing custom editor tab owned by the calling plugin.
//
// Toolbar update semantics:
//   - Non-empty Toolbar replaces the existing toolbar.
//   - Empty Toolbar with UpdateToolbar == false leaves the existing toolbar unchanged.
//   - Empty Toolbar with UpdateToolbar == true explicitly clears the toolbar.
//
// Monochrome IconSVG payloads should use currentColor to adapt to Light/Dark
// themes; set IconSVGDark only when a distinct dark-theme variant is needed.
type UpdateEditorTabRequest struct {
	ID            string            `json:"id"`
	Title         string            `json:"title,omitempty"`
	Subtitle      string            `json:"subtitle,omitempty"`
	Icon          string            `json:"icon,omitempty"`
	IconSVG       string            `json:"icon_svg,omitempty"`
	IconSVGDark   string            `json:"icon_svg_dark,omitempty"`
	Dirty         *bool             `json:"dirty,omitempty"`
	LayoutMode    string            `json:"layout_mode,omitempty"`
	Toolbar       []ViewToolbarItem `json:"toolbar,omitempty"`
	UpdateToolbar bool              `json:"update_toolbar,omitempty"`
	Root          *ViewNode         `json:"root,omitempty"`
}

// CloseEditorTabRequest closes an open plugin-owned custom editor tab by ID.
type CloseEditorTabRequest struct {
	ID string `json:"id"`
}

// UpdateDataTable incrementally replaces a NodeDataTable's data on a tool window
// or custom editor tab without flickering or rebuilding sibling controls.
func (c *Client) UpdateDataTable(req UpdateDataTableRequest) error {
	_, err := c.callJSON(ServiceViews, MethodViewUpdateDataTable, req, nil, nil)
	return err
}

// OpenEditorTab opens a plugin-owned custom editor tab and binds onEvent to its
// interactive view events. The returned Handle (with ABI out_handle taking
// precedence when non-zero) automatically closes the tab when the plugin deactivates.
func (c *Client) OpenEditorTab(req OpenEditorTabRequest, onEvent func(ViewEvent) error) (OpenEditorTabResponse, error) {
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
	var resp OpenEditorTabResponse
	h, err := c.callJSON(ServiceViews, MethodViewOpenEditorTab, req, cb, &resp)
	if err != nil {
		return OpenEditorTabResponse{}, err
	}
	if h != 0 {
		resp.Handle = h
	}
	if resp.ID == "" {
		resp.ID = req.ID
	}
	return resp, nil
}

// UpdateEditorTab updates an existing plugin-owned custom editor tab.
func (c *Client) UpdateEditorTab(req UpdateEditorTabRequest) error {
	_, err := c.callJSON(ServiceViews, MethodViewUpdateEditorTab, req, nil, nil)
	return err
}

// CloseEditorTab closes an open plugin-owned custom editor tab by ID.
func (c *Client) CloseEditorTab(id string) error {
	_, err := c.callJSON(ServiceViews, MethodViewCloseEditorTab, CloseEditorTabRequest{ID: id}, nil, nil)
	return err
}
