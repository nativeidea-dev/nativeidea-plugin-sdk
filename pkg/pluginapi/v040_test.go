package pluginapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

func TestViewsV040RichNodesDataTableAndEditorTabs(t *testing.T) {
	// Include a non-zero JSON handle (999) to verify ABI out_handle takes precedence.
	openTabResp, _ := json.Marshal(OpenEditorTabResponse{ID: "tab.grid.1", Handle: 999})
	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceViews + "." + MethodViewOpenEditorTab: openTabResp,
		},
	}
	client := NewClient(rc)

	// 1. RegisterToolWindow with LayoutMode, SVG icons, Toolbar, and rich tree + split + tabs + datatable + controls.
	var receivedEvents []ViewEvent
	h, err := client.RegisterToolWindow(RegisterToolWindowRequest{
		ID:          "acme.explorer",
		Title:       "Explorer",
		Slot:        SlotLeftTop,
		IconSVG:     `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="currentColor"/></svg>`,
		IconSVGDark: `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="#fff"/></svg>`,
		LayoutMode:  LayoutModeFill,
		Toolbar: []ViewToolbarItem{
			{ID: "add", Kind: ToolbarItemButton, Icon: "plus", Tooltip: "Add", Primary: true},
			{ID: "filter", Kind: ToolbarItemInput, Placeholder: "Filter...", Value: "prod"},
			{ID: "env", Kind: ToolbarItemSelect, Value: "prod", Options: []string{"dev", "prod"}},
			{ID: "readonly", Kind: ToolbarItemToggle, Label: "RO", Active: true},
			{Kind: ToolbarItemSpacer},
			{Kind: ToolbarItemSeparator},
			{ID: "count", Kind: ToolbarItemBadge, Label: "3"},
		},
		Root: ViewNode{
			ID:        "split-root",
			Type:      NodeSplit,
			Direction: SplitVertical,
			Ratio:     0.35,
			First: &ViewNode{
				ID:   "tree-1",
				Type: NodeTree,
				Items: []ViewListItem{
					{
						ID:          "node-1",
						Title:       "Primary",
						Subtitle:    "localhost",
						Badge:       "12",
						Icon:        "server",
						IconSVG:     `<svg viewBox="0 0 16 16"/>`,
						StatusDot:   StatusDotConnected,
						HasChildren: true,
						Expanded:    true,
						Selected:    true,
						ContextMenu: []ViewMenuItem{
							{ID: "refresh", Label: "Refresh", Icon: "refresh"},
							{Separator: true},
							{ID: "delete", Label: "Remove", Danger: true, Disabled: false},
						},
						Children: []ViewListItem{
							{ID: "node-1-child", Title: "Items", StatusDot: StatusDotReadOnly},
						},
					},
				},
			},
			Second: &ViewNode{
				ID:        "tabs-1",
				Type:      NodeTabs,
				ActiveTab: "results",
				Tabs: []ViewTab{
					{
						ID:        "results",
						Title:     "Results",
						Badge:     "2 rows",
						Closeable: true,
						Root: ViewNode{
							ID:   "grid-1",
							Type: NodeDataTable,
							Table: &ViewDataTable{
								Columns: []ViewTableColumn{
									{Key: "id", Title: "ID", TypeLabel: "int64", Width: 80, Align: TableAlignRight, Sortable: true, Fixed: true},
									{Key: "name", Title: "Name", TypeLabel: "text", Width: 200, Align: TableAlignLeft, Sortable: true, Editable: true},
								},
								Rows: [][]ViewTableCell{
									{{Value: "1"}, {Value: "Alice", State: TableCellStateModified, Tooltip: "Edited"}},
									{{Value: "2"}, {IsNull: true}},
								},
								TotalRows:   250,
								PageOffset:  0,
								Sort:        &ViewTableSort{ColumnKey: "id", Descending: true},
								RowHeader:   true,
								CellSelect:  true,
								MultiSelect: true,
								Editable:    true,
								EmptyText:   "No rows",
								ContextMenu: []ViewMenuItem{{ID: "copy", Label: "Copy"}},
							},
						},
					},
					{
						ID:    "controls",
						Title: "Controls",
						Root: ViewNode{
							Type: NodeColumn,
							Children: []ViewNode{
								{ID: "tb-inline", Type: NodeToolbar, ToolbarItems: []ViewToolbarItem{{ID: "run", Kind: ToolbarItemButton, Label: "Run"}}},
								{ID: "in-1", Type: NodeInput, Value: "abc", Placeholder: "Search", ReadOnly: false, SubmitOnEnter: true},
								{ID: "sel-1", Type: NodeSelect, Value: "a", Options: []string{"a", "b"}},
								{ID: "chk-1", Type: NodeCheckbox, Label: "Auto-refresh", Checked: true},
								{ID: "code-1", Type: NodeCode, Language: "json", Text: `{"ok":true}`, MaxLines: 10},
								{ID: "spin-1", Type: NodeSpinner, Text: "Loading..."},
								{ID: "prog-1", Type: NodeProgress, Progress: 0.75, Indeterminate: false, Text: "75%"},
							},
						},
					},
				},
			},
		},
	}, func(ev ViewEvent) error {
		receivedEvents = append(receivedEvents, ev)
		return nil
	})
	if err != nil || h == 0 {
		t.Fatalf("RegisterToolWindow: h=%d err=%v", h, err)
	}

	var decodedTW RegisterToolWindowRequest
	if err := json.Unmarshal(rc.calls[0].payload, &decodedTW); err != nil {
		t.Fatalf("decode RegisterToolWindowRequest: %v", err)
	}
	if decodedTW.LayoutMode != LayoutModeFill || len(decodedTW.Toolbar) != 7 ||
		decodedTW.Root.Type != NodeSplit || decodedTW.Root.Ratio != 0.35 ||
		decodedTW.Root.First == nil || decodedTW.Root.Second == nil {
		t.Fatalf("unexpected decoded RegisterToolWindowRequest: %+v", decodedTW)
	}
	item := decodedTW.Root.First.Items[0]
	if item.StatusDot != StatusDotConnected || !item.HasChildren || !item.Selected || len(item.ContextMenu) != 3 || !item.ContextMenu[1].Separator {
		t.Fatalf("unexpected decoded ViewListItem: %+v", item)
	}
	tbl := decodedTW.Root.Second.Tabs[0].Root.Table
	if tbl == nil || len(tbl.Columns) != 2 || len(tbl.Rows) != 2 || !tbl.Rows[1][1].IsNull || tbl.Sort == nil || !tbl.Sort.Descending {
		t.Fatalf("unexpected decoded ViewDataTable: %+v", tbl)
	}
	controls := decodedTW.Root.Second.Tabs[1].Root.Children
	if controls[1].Type != NodeInput || !controls[1].SubmitOnEnter ||
		controls[2].Type != NodeSelect || len(controls[2].Options) != 2 ||
		controls[3].Type != NodeCheckbox || !controls[3].Checked || controls[3].Label != "Auto-refresh" ||
		controls[4].Type != NodeCode || controls[4].MaxLines != 10 ||
		controls[5].Type != NodeSpinner ||
		controls[6].Type != NodeProgress || controls[6].Progress != 0.75 {
		t.Fatalf("unexpected decoded control nodes: %+v", controls)
	}

	// Verify zero-valued Row: 0 and Column: 0 serialize cleanly in ViewEvent without ambiguity.
	zeroEv := ViewEvent{
		ToolWindowID: "acme.explorer",
		NodeID:       "grid-1",
		EventType:    ViewEventEditCell,
		ColumnKey:    "id",
		Row:          intPtr(0),
		Column:       intPtr(0),
		Value:        "",
		SetNull:      true,
		SelectedRows: []int{0, 2},
	}
	evBytes, err := json.Marshal(zeroEv)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(evBytes), `"row":0`) || !strings.Contains(string(evBytes), `"column":0`) || !strings.Contains(string(evBytes), `"set_null":true`) {
		t.Fatalf("expected explicit zero row/col and set_null in JSON, got %s", evBytes)
	}
	if _, err := rc.calls[0].cb(evBytes); err != nil {
		t.Fatalf("tool window callback: %v", err)
	}
	if len(receivedEvents) != 1 || receivedEvents[0].Row == nil || *receivedEvents[0].Row != 0 ||
		receivedEvents[0].Column == nil || *receivedEvents[0].Column != 0 || !receivedEvents[0].SetNull {
		t.Fatalf("unexpected received ViewEvent: %+v", receivedEvents)
	}

	// P1-1: Verify ViewEventContextMenu serialization/deserialization for tree/list and datatable.
	treeCtxEv := ViewEvent{
		ToolWindowID: "acme.explorer",
		NodeID:       "tree-1",
		ItemID:       "node-1",
		MenuItemID:   "refresh",
		EventType:    ViewEventContextMenu,
	}
	treeCtxRaw, err := json.Marshal(treeCtxEv)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(treeCtxRaw), `"menu_item_id":"refresh"`) || !strings.Contains(string(treeCtxRaw), `"item_id":"node-1"`) {
		t.Fatalf("unexpected tree context_menu JSON: %s", treeCtxRaw)
	}
	if _, err := rc.calls[0].cb(treeCtxRaw); err != nil {
		t.Fatalf("tree context_menu callback: %v", err)
	}
	if got := receivedEvents[len(receivedEvents)-1]; got.EventType != ViewEventContextMenu ||
		got.NodeID != "tree-1" || got.ItemID != "node-1" || got.MenuItemID != "refresh" {
		t.Fatalf("unexpected decoded tree context_menu event: %+v", got)
	}

	tableCtxEv := ViewEvent{
		EditorTabID:  "tab.grid.1",
		NodeID:       "grid-1",
		MenuItemID:   "copy",
		EventType:    ViewEventContextMenu,
		Row:          intPtr(0),
		Column:       intPtr(1),
		SelectedRows: []int{0, 1},
	}
	tableCtxRaw, err := json.Marshal(tableCtxEv)
	if err != nil {
		t.Fatal(err)
	}
	var decodedTableCtx ViewEvent
	if err := json.Unmarshal(tableCtxRaw, &decodedTableCtx); err != nil {
		t.Fatalf("decode table context_menu event: %v", err)
	}
	if decodedTableCtx.EventType != ViewEventContextMenu || decodedTableCtx.NodeID != "grid-1" ||
		decodedTableCtx.MenuItemID != "copy" || decodedTableCtx.Row == nil || *decodedTableCtx.Row != 0 ||
		decodedTableCtx.Column == nil || *decodedTableCtx.Column != 1 || len(decodedTableCtx.SelectedRows) != 2 {
		t.Fatalf("unexpected decoded table context_menu event: %+v", decodedTableCtx)
	}

	// Nil Row/Column and empty MenuItemID must be omitted from JSON.
	sortEvBytes, err := json.Marshal(ViewEvent{
		ToolWindowID: "acme.explorer",
		NodeID:       "grid-1",
		EventType:    ViewEventSort,
		ColumnKey:    "name",
		Descending:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sortEvBytes), `"row"`) || strings.Contains(string(sortEvBytes), `"column"`) || strings.Contains(string(sortEvBytes), `"menu_item_id"`) {
		t.Fatalf("expected nil row/column and empty menu_item_id to be omitted, got %s", sortEvBytes)
	}

	// 2. P1-2: UpdateToolWindow preserve vs explicit toolbar clear.
	if err := client.UpdateToolWindow(UpdateToolWindowRequest{
		ID:         "acme.explorer",
		LayoutMode: LayoutModeFill,
		Root:       ViewNode{Type: NodeSpinner, Text: "Refreshing..."},
	}); err != nil {
		t.Fatalf("UpdateToolWindow preserve: %v", err)
	}
	preserveTWPayload := string(rc.calls[len(rc.calls)-1].payload)
	if strings.Contains(preserveTWPayload, `"toolbar"`) || strings.Contains(preserveTWPayload, `"update_toolbar"`) {
		t.Fatalf("preserve toolbar payload should omit toolbar/update_toolbar, got %s", preserveTWPayload)
	}

	if err := client.UpdateToolWindow(UpdateToolWindowRequest{
		ID:            "acme.explorer",
		UpdateToolbar: true,
		Root:          ViewNode{Type: NodeText, Text: "Done"},
	}); err != nil {
		t.Fatalf("UpdateToolWindow clear toolbar: %v", err)
	}
	clearTWPayload := string(rc.calls[len(rc.calls)-1].payload)
	if !strings.Contains(clearTWPayload, `"update_toolbar":true`) || strings.Contains(clearTWPayload, `"toolbar"`) {
		t.Fatalf("explicit clear toolbar payload unexpected: %s", clearTWPayload)
	}

	// 3. UpdateDataTable incremental RPC.
	if err := client.UpdateDataTable(UpdateDataTableRequest{
		SurfaceKind: SurfaceKindEditorTab,
		SurfaceID:   "tab.grid.1",
		NodeID:      "grid-1",
		Table: ViewDataTable{
			Columns: []ViewTableColumn{{Key: "k", Title: "Key"}},
			Rows:    [][]ViewTableCell{{{Value: "v1"}}},
			Loading: false,
		},
	}); err != nil {
		t.Fatalf("UpdateDataTable: %v", err)
	}
	updDTCall := rc.calls[len(rc.calls)-1]
	if updDTCall.service != ServiceViews || updDTCall.method != MethodViewUpdateDataTable {
		t.Fatalf("unexpected updateDataTable call: %+v", updDTCall)
	}

	// 4. OpenEditorTab (verify ABI out_handle overrides JSON handle 999), UpdateEditorTab (icons + preserve/clear toolbar), CloseEditorTab.
	var tabEvents []ViewEvent
	tabResp, err := client.OpenEditorTab(OpenEditorTabRequest{
		ID:          "tab.grid.1",
		Title:       "users",
		Subtitle:    "public.users",
		IconSVG:     `<svg viewBox="0 0 16 16"/>`,
		IconSVGDark: `<svg viewBox="0 0 16 16"/>`,
		Dirty:       true,
		LayoutMode:  LayoutModeFill,
		Toolbar:     []ViewToolbarItem{{ID: "save", Kind: ToolbarItemButton, Label: "Apply", Primary: true}},
		Root:        ViewNode{ID: "grid-1", Type: NodeDataTable, Table: &ViewDataTable{Loading: true}},
		Focus:       true,
	}, func(ev ViewEvent) error {
		tabEvents = append(tabEvents, ev)
		return nil
	})
	if err != nil {
		t.Fatalf("OpenEditorTab: %v", err)
	}
	if tabResp.ID != "tab.grid.1" || tabResp.Handle == 0 || tabResp.Handle == 999 {
		t.Fatalf("expected ABI out_handle to override JSON handle 999, got %+v", tabResp)
	}
	openTabCall := rc.calls[len(rc.calls)-1]
	if openTabCall.service != ServiceViews || openTabCall.method != MethodViewOpenEditorTab || openTabCall.cb == nil {
		t.Fatalf("unexpected openEditorTab call: %+v", openTabCall)
	}
	tabEvBytes, _ := json.Marshal(ViewEvent{
		EditorTabID: "tab.grid.1",
		EventType:   ViewEventTabSelect,
		TabID:       "ddl",
	})
	if _, err := openTabCall.cb(tabEvBytes); err != nil {
		t.Fatalf("editor tab callback: %v", err)
	}
	if len(tabEvents) != 1 || tabEvents[0].EditorTabID != "tab.grid.1" || tabEvents[0].TabID != "ddl" {
		t.Fatalf("unexpected tabEvents: %+v", tabEvents)
	}

	// Preserve toolbar + update icon fields on UpdateEditorTabRequest.
	if err := client.UpdateEditorTab(UpdateEditorTabRequest{
		ID:          "tab.grid.1",
		Title:       "users (saved)",
		Subtitle:    "public.users",
		Icon:        "table",
		IconSVG:     `<svg viewBox="0 0 16 16"/>`,
		IconSVGDark: `<svg viewBox="0 0 16 16" fill="#fff"/>`,
		Dirty:       boolPtr(false),
	}); err != nil {
		t.Fatalf("UpdateEditorTab preserve: %v", err)
	}
	updTabCall := rc.calls[len(rc.calls)-1]
	updTabPayload := string(updTabCall.payload)
	if updTabCall.service != ServiceViews || updTabCall.method != MethodViewUpdateEditorTab ||
		!strings.Contains(updTabPayload, `"dirty":false`) ||
		!strings.Contains(updTabPayload, `"icon":"table"`) ||
		!strings.Contains(updTabPayload, `"icon_svg"`) ||
		!strings.Contains(updTabPayload, `"icon_svg_dark"`) ||
		strings.Contains(updTabPayload, `"update_toolbar"`) {
		t.Fatalf("unexpected updateEditorTab preserve call: %s", updTabPayload)
	}

	// Explicitly clear toolbar on UpdateEditorTabRequest.
	if err := client.UpdateEditorTab(UpdateEditorTabRequest{
		ID:            "tab.grid.1",
		UpdateToolbar: true,
	}); err != nil {
		t.Fatalf("UpdateEditorTab clear toolbar: %v", err)
	}
	clearTabPayload := string(rc.calls[len(rc.calls)-1].payload)
	if !strings.Contains(clearTabPayload, `"update_toolbar":true`) || strings.Contains(clearTabPayload, `"toolbar"`) {
		t.Fatalf("unexpected updateEditorTab clear toolbar payload: %s", clearTabPayload)
	}

	if err := client.CloseEditorTab("tab.grid.1"); err != nil {
		t.Fatalf("CloseEditorTab: %v", err)
	}
	closeTabCall := rc.calls[len(rc.calls)-1]
	if closeTabCall.service != ServiceViews || closeTabCall.method != MethodViewCloseEditorTab || string(closeTabCall.payload) != `{"id":"tab.grid.1"}` {
		t.Fatalf("unexpected closeEditorTab call: %+v %s", closeTabCall, closeTabCall.payload)
	}
}

func TestEditorVirtualDocToolbarAndActionArgs(t *testing.T) {
	openVirtOut, _ := json.Marshal(OpenVirtualDocumentResponse{DocumentID: "vdoc-1", Path: "scratch/console.sql"})
	getDocOut, _ := json.Marshal(GetDocumentResponse{
		HasDocument: true,
		Document: &EditorDocumentSnapshot{
			ID:         "vdoc-1",
			Path:       "scratch/console.sql",
			LanguageID: "sql",
			Version:    5,
			Text:       "SELECT 1;",
			Dirty:      true,
			Caret:      EditorPosition{Line: 0, Column: 9},
		},
	})
	hasActOut, _ := json.Marshal(HasActionResponse{Exists: true})
	execOut, _ := json.Marshal(ExecuteActionResponse{Executed: true, ActionID: "acme.target.open"})

	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceEditor + "." + MethodEditorOpenVirtualDocument: openVirtOut,
			ServiceEditor + "." + MethodEditorGetDocument:         getDocOut,
			ServiceActions + "." + MethodActionHas:                hasActOut,
			ServiceEditor + "." + MethodEditorExecuteAction:       execOut,
		},
	}
	client := NewClient(rc)

	// 1. OpenVirtualDocument
	vresp, err := client.OpenVirtualDocument(OpenVirtualDocumentRequest{
		ID:          "console-1",
		Title:       "Console 1",
		LanguageID:  "sql",
		Content:     "SELECT 1;",
		PersistPath: "consoles/console-1.sql",
		Focus:       true,
	})
	if err != nil || vresp.DocumentID != "vdoc-1" || vresp.Path != "scratch/console.sql" {
		t.Fatalf("OpenVirtualDocument = %+v, err=%v", vresp, err)
	}

	// 2. GetDocument
	docResp, err := client.GetDocument(GetDocumentRequest{DocumentID: "vdoc-1"})
	if err != nil || !docResp.HasDocument || docResp.Document == nil || !docResp.Document.Dirty || docResp.Document.Text != "SELECT 1;" {
		t.Fatalf("GetDocument = %+v, err=%v", docResp, err)
	}

	// 3. SetEditorToolbar
	var tbEvents []ViewEvent
	tbHandle, err := client.SetEditorToolbar(SetEditorToolbarRequest{
		ID:         "console.toolbar",
		DocumentID: "vdoc-1",
		LanguageID: "sql",
		Glob:       "*.sql",
		Items: []ViewToolbarItem{
			{ID: "exec", Kind: ToolbarItemButton, Label: "Execute", Primary: true},
			{ID: "target", Kind: ToolbarItemSelect, Value: "primary", Options: []string{"primary", "replica"}},
		},
	}, func(ev ViewEvent) error {
		tbEvents = append(tbEvents, ev)
		return nil
	})
	if err != nil || tbHandle == 0 {
		t.Fatalf("SetEditorToolbar = h=%d err=%v", tbHandle, err)
	}
	tbCall := rc.calls[len(rc.calls)-1]
	if tbCall.service != ServiceEditor || tbCall.method != MethodEditorSetToolbar || tbCall.cb == nil {
		t.Fatalf("unexpected setEditorToolbar call: %+v", tbCall)
	}
	tbEvBytes, _ := json.Marshal(ViewEvent{
		DocumentID: "vdoc-1",
		EventType:  ViewEventToolbar,
		ItemID:     "exec",
	})
	if _, err := tbCall.cb(tbEvBytes); err != nil {
		t.Fatalf("editor toolbar callback: %v", err)
	}
	if len(tbEvents) != 1 || tbEvents[0].DocumentID != "vdoc-1" || tbEvents[0].ItemID != "exec" {
		t.Fatalf("unexpected tbEvents: %+v", tbEvents)
	}

	// 4. HasAction & ExecuteActionWithArgs + ActionInvokeEvent.Args round-trip
	hasResp, err := client.HasAction("acme.target.open")
	if err != nil || !hasResp.Exists {
		t.Fatalf("HasAction = %+v, err=%v", hasResp, err)
	}
	args := json.RawMessage(`{"source":"panel","limit":50}`)
	execResp, err := client.ExecuteActionWithArgs(ExecuteActionRequest{
		ActionID: "acme.target.open",
		Scope:    "workbench",
		Args:     args,
	})
	if err != nil || !execResp.Executed {
		t.Fatalf("ExecuteActionWithArgs = %+v, err=%v", execResp, err)
	}
	var decodedExec ExecuteActionRequest
	if err := json.Unmarshal(rc.calls[len(rc.calls)-1].payload, &decodedExec); err != nil {
		t.Fatalf("decode ExecuteActionRequest: %v", err)
	}
	if string(decodedExec.Args) != string(args) {
		t.Fatalf("ExecuteActionRequest.Args = %s, want %s", decodedExec.Args, args)
	}

	// P2-6: ExecuteActionWithArgs edge cases: explicit JSON "null" and invalid RawMessage.
	if _, err := client.ExecuteActionWithArgs(ExecuteActionRequest{
		ActionID: "acme.target.open",
		Args:     json.RawMessage("null"),
	}); err != nil {
		t.Fatalf("ExecuteActionWithArgs null args: %v", err)
	}
	nullPayload := string(rc.calls[len(rc.calls)-1].payload)
	if !strings.Contains(nullPayload, `"args":null`) {
		t.Fatalf("expected explicit args:null in JSON, got %s", nullPayload)
	}
	callsBeforeInvalid := len(rc.calls)
	if _, err := client.ExecuteActionWithArgs(ExecuteActionRequest{
		ActionID: "acme.target.open",
		Args:     json.RawMessage("{invalid-json"),
	}); err == nil || !strings.Contains(err.Error(), "encode") {
		t.Fatalf("expected JSON encode error for invalid RawMessage, got %v", err)
	}
	if len(rc.calls) != callsBeforeInvalid {
		t.Fatal("invalid json.RawMessage should fail before invoking host")
	}

	var gotArgs json.RawMessage
	if _, err := client.RegisterAction(RegisterActionRequest{ID: "acme.target.open", Title: "Open"}, func(ev ActionInvokeEvent) (ActionInvokeResult, error) {
		gotArgs = ev.Args
		return ActionInvokeResult{OK: true}, nil
	}); err != nil {
		t.Fatal(err)
	}
	actIn, _ := json.Marshal(ActionInvokeEvent{ActionID: "acme.target.open", Args: args})
	if _, err := rc.calls[len(rc.calls)-1].cb(actIn); err != nil {
		t.Fatalf("action callback: %v", err)
	}
	if string(gotArgs) != string(args) {
		t.Fatalf("ActionInvokeEvent.Args = %s, want %s", gotArgs, args)
	}
}

func TestUIV040StatefulDialogsAndFilePickers(t *testing.T) {
	rc := &recordingCaller{}
	client := NewClient(rc)

	// 1. ShowModalDialog with single ID, Tabs, read-only Body, StatusBanner, KeepOpen button, and multiple callbacks.
	var modalResults []ModalDialogResult
	h, err := client.ShowModalDialog(ShowModalDialogRequest{
		ID:    "conn.dialog.1",
		Title: "Configure Profile",
		Width: 560,
		Tabs: []ModalDialogTab{
			{
				ID:    "general",
				Title: "General",
				Fields: []SettingsField{
					{Key: "host", Type: FieldString, Label: "Host", Default: "127.0.0.1"},
				},
			},
			{
				ID:    "preview",
				Title: "Preview",
				Body:  &ViewNode{Type: NodeCode, Language: "json", Text: `{"tls":true}`},
			},
		},
		StatusBanner: &ModalStatusBanner{
			Severity: SeverityInfo,
			Text:     "Testing connection...",
			Loading:  true,
		},
		Buttons: []ModalDialogButton{
			{ID: "test", Label: "Test", KeepOpen: true},
			{ID: "save", Label: "Save", Primary: true, Disabled: true},
		},
	}, func(res ModalDialogResult) error {
		modalResults = append(modalResults, res)
		return nil
	})
	if err != nil || h == 0 {
		t.Fatalf("ShowModalDialog = h=%d err=%v", h, err)
	}
	if strings.Contains(string(rc.calls[0].payload), `"dialog_id"`) {
		t.Fatalf("ShowModalDialogRequest must use single id field without dialog_id: %s", rc.calls[0].payload)
	}
	var decodedModal ShowModalDialogRequest
	if err := json.Unmarshal(rc.calls[0].payload, &decodedModal); err != nil {
		t.Fatalf("decode ShowModalDialogRequest: %v", err)
	}
	if decodedModal.ID != "conn.dialog.1" || len(decodedModal.Tabs) != 2 ||
		decodedModal.StatusBanner == nil || !decodedModal.StatusBanner.Loading ||
		!decodedModal.Buttons[0].KeepOpen || !decodedModal.Buttons[1].Disabled {
		t.Fatalf("unexpected ShowModalDialogRequest: %+v", decodedModal)
	}

	// P2-6: KeepOpen triggers multiple callbacks before final submit / cancel.
	res1, _ := json.Marshal(ModalDialogResult{DialogID: "conn.dialog.1", ButtonID: "test", Values: map[string]any{"host": "127.0.0.1"}})
	res2, _ := json.Marshal(ModalDialogResult{DialogID: "conn.dialog.1", ButtonID: "test", Values: map[string]any{"host": "10.0.0.2"}})
	res3, _ := json.Marshal(ModalDialogResult{DialogID: "conn.dialog.1", Cancelled: true})
	for _, raw := range [][]byte{res1, res2, res3} {
		if _, err := rc.calls[0].cb(raw); err != nil {
			t.Fatalf("modal callback: %v", err)
		}
	}
	if len(modalResults) != 3 ||
		modalResults[0].ButtonID != "test" || modalResults[0].Values["host"] != "127.0.0.1" ||
		modalResults[1].ButtonID != "test" || modalResults[1].Values["host"] != "10.0.0.2" ||
		!modalResults[2].Cancelled {
		t.Fatalf("unexpected KeepOpen + Cancelled modalResults: %+v", modalResults)
	}

	// 2. P1-2 & P1-3: UpdateModalDialog preserve vs explicit clear (ClearStatusBanner / UpdateTabs) & CloseModalDialog.
	if err := client.UpdateModalDialog(UpdateModalDialogRequest{
		ID:             "conn.dialog.1",
		Title:          "Configure Profile (Verified)",
		FieldValues:    map[string]any{"host": "127.0.0.1"},
		FieldDisabled:  map[string]bool{"host": false},
		ButtonDisabled: map[string]bool{"save": false},
	}); err != nil {
		t.Fatalf("UpdateModalDialog preserve: %v", err)
	}
	updPreserve := string(rc.calls[len(rc.calls)-1].payload)
	if rc.calls[len(rc.calls)-1].service != ServiceUI || rc.calls[len(rc.calls)-1].method != MethodUIUpdateModalDialog ||
		!strings.Contains(updPreserve, `"id":"conn.dialog.1"`) ||
		strings.Contains(updPreserve, `"status_banner"`) ||
		strings.Contains(updPreserve, `"clear_status_banner"`) ||
		strings.Contains(updPreserve, `"tabs"`) ||
		strings.Contains(updPreserve, `"update_tabs"`) {
		t.Fatalf("unexpected UpdateModalDialog preserve payload: %s", updPreserve)
	}

	if err := client.UpdateModalDialog(UpdateModalDialogRequest{
		ID:                "conn.dialog.1",
		ClearStatusBanner: true,
		UpdateTabs:        true,
	}); err != nil {
		t.Fatalf("UpdateModalDialog explicit clear: %v", err)
	}
	updClear := string(rc.calls[len(rc.calls)-1].payload)
	if !strings.Contains(updClear, `"clear_status_banner":true`) || !strings.Contains(updClear, `"update_tabs":true`) ||
		strings.Contains(updClear, `"status_banner"`) || strings.Contains(updClear, `"tabs"`) {
		t.Fatalf("unexpected UpdateModalDialog explicit clear payload: %s", updClear)
	}

	if err := client.CloseModalDialog("conn.dialog.1"); err != nil {
		t.Fatalf("CloseModalDialog: %v", err)
	}
	closeModalCall := rc.calls[len(rc.calls)-1]
	if closeModalCall.service != ServiceUI || closeModalCall.method != MethodUICloseModalDialog || string(closeModalCall.payload) != `{"id":"conn.dialog.1"}` {
		t.Fatalf("unexpected closeModalDialog call: %+v %s", closeModalCall, closeModalCall.payload)
	}

	// 3. PickFiles (selected + Cancelled: true decoding)
	var pickResults []PickFilesResult
	pickH, err := client.PickFiles(PickFilesRequest{
		Title:    "Select Certificate",
		Filters:  []FileDialogFilter{{Name: "PEM Files", Extensions: []string{"pem", "crt"}}},
		Multiple: true,
		StartDir: "/workspace",
	}, func(res PickFilesResult) error {
		pickResults = append(pickResults, res)
		return nil
	})
	if err != nil || pickH == 0 {
		t.Fatalf("PickFiles = h=%d err=%v", pickH, err)
	}
	pickCall := rc.calls[len(rc.calls)-1]
	if pickCall.service != ServiceUI || pickCall.method != MethodUIPickFiles || pickCall.cb == nil {
		t.Fatalf("unexpected pickFiles call: %+v", pickCall)
	}
	pickBytes, _ := json.Marshal(PickFilesResult{Paths: []string{"/workspace/ca.pem"}})
	pickCancelBytes, _ := json.Marshal(PickFilesResult{Cancelled: true})
	if _, err := pickCall.cb(pickBytes); err != nil {
		t.Fatalf("pickFiles callback: %v", err)
	}
	if _, err := pickCall.cb(pickCancelBytes); err != nil {
		t.Fatalf("pickFiles cancel callback: %v", err)
	}
	if len(pickResults) != 2 || pickResults[0].Cancelled || len(pickResults[0].Paths) != 1 || !pickResults[1].Cancelled || len(pickResults[1].Paths) != 0 {
		t.Fatalf("unexpected pickResults: %+v", pickResults)
	}

	// 4. ChooseSaveDestination (selected + Cancelled: true decoding)
	var saveResults []ChooseSaveDestinationResult
	saveH, err := client.ChooseSaveDestination(ChooseSaveDestinationRequest{
		Title:       "Export CSV",
		DefaultName: "export.csv",
		Filters:     []FileDialogFilter{{Name: "CSV", Extensions: []string{"csv"}}},
	}, func(res ChooseSaveDestinationResult) error {
		saveResults = append(saveResults, res)
		return nil
	})
	if err != nil || saveH == 0 {
		t.Fatalf("ChooseSaveDestination = h=%d err=%v", saveH, err)
	}
	saveCall := rc.calls[len(rc.calls)-1]
	if saveCall.service != ServiceUI || saveCall.method != MethodUIChooseSaveDestination || saveCall.cb == nil {
		t.Fatalf("unexpected chooseSaveDestination call: %+v", saveCall)
	}
	saveBytes, _ := json.Marshal(ChooseSaveDestinationResult{Path: "/workspace/export.csv"})
	saveCancelBytes, _ := json.Marshal(ChooseSaveDestinationResult{Cancelled: true})
	if _, err := saveCall.cb(saveBytes); err != nil {
		t.Fatalf("chooseSaveDestination callback: %v", err)
	}
	if _, err := saveCall.cb(saveCancelBytes); err != nil {
		t.Fatalf("chooseSaveDestination cancel callback: %v", err)
	}
	if len(saveResults) != 2 || saveResults[0].Cancelled || saveResults[0].Path != "/workspace/export.csv" || !saveResults[1].Cancelled || saveResults[1].Path != "" {
		t.Fatalf("unexpected saveResults: %+v", saveResults)
	}
}

func TestSecretsSSHAndInitConfig(t *testing.T) {
	availOut, _ := json.Marshal(SecretsAvailableResponse{Available: true})
	getOut, _ := json.Marshal(SecretsGetResponse{Value: "s3cr3t", Found: true})
	profilesOut, _ := json.Marshal(SSHListProfilesResponse{
		Profiles: []SSHProfileInfo{
			{ID: "bastion", Name: "Prod Bastion", Host: "bastion.example.com", Port: 22, User: "ops", AuthType: SSHAuthTypeAgent},
		},
	})
	// Include a non-zero JSON handle (777) to verify ABI out_handle takes precedence.
	tunnelOut, _ := json.Marshal(SSHOpenTunnelResponse{
		TunnelID:  "tun-1",
		LocalAddr: "127.0.0.1:54321",
		LocalHost: "127.0.0.1",
		LocalPort: 54321,
		Handle:    777,
	})

	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceSecrets + "." + MethodSecretsAvailable: availOut,
			ServiceSecrets + "." + MethodSecretsGet:       getOut,
			ServiceSSH + "." + MethodSSHListProfiles:      profilesOut,
			ServiceSSH + "." + MethodSSHOpenTunnel:        tunnelOut,
		},
	}
	client := NewClient(rc)

	// Secrets
	avail, err := client.SecretsAvailable()
	if err != nil || !avail.Available {
		t.Fatalf("SecretsAvailable = %+v, err=%v", avail, err)
	}
	if err := client.SecretsSet("profile:1:password", "s3cr3t"); err != nil {
		t.Fatalf("SecretsSet: %v", err)
	}
	got, err := client.SecretsGet("profile:1:password")
	if err != nil || !got.Found || got.Value != "s3cr3t" {
		t.Fatalf("SecretsGet = %+v, err=%v", got, err)
	}

	// P2-6: SecretsGet distinguishes Found: false from Found: true with empty string value.
	rc.respMap[ServiceSecrets+"."+MethodSecretsGet] = []byte(`{"found":false}`)
	notFound, err := client.SecretsGet("missing")
	if err != nil || notFound.Found || notFound.Value != "" {
		t.Fatalf("SecretsGet missing = %+v, err=%v", notFound, err)
	}
	rc.respMap[ServiceSecrets+"."+MethodSecretsGet] = []byte(`{"found":true,"value":""}`)
	emptySecret, err := client.SecretsGet("empty")
	if err != nil || !emptySecret.Found || emptySecret.Value != "" {
		t.Fatalf("SecretsGet empty string = %+v, err=%v", emptySecret, err)
	}

	if err := client.SecretsDelete("profile:1:password"); err != nil {
		t.Fatalf("SecretsDelete: %v", err)
	}

	// P2-5: SecretsGetResponse & SecretsSetRequest redact Value under %v, %+v, %#v, %s (value & pointer).
	const secretPlain = "super-sensitive-token-999"
	getVal := SecretsGetResponse{Value: secretPlain, Found: true}
	setVal := SecretsSetRequest{Key: "db.prod", Value: secretPlain}
	for _, formatted := range []string{
		fmt.Sprintf("%v", getVal),
		fmt.Sprintf("%+v", getVal),
		fmt.Sprintf("%#v", getVal),
		fmt.Sprintf("%s", getVal),
		fmt.Sprintf("%v", &getVal),
		fmt.Sprintf("%+v", &getVal),
		fmt.Sprintf("%#v", &getVal),
		fmt.Sprintf("%v", setVal),
		fmt.Sprintf("%+v", setVal),
		fmt.Sprintf("%#v", setVal),
		fmt.Sprintf("%s", setVal),
		fmt.Sprintf("%v", &setVal),
		fmt.Sprintf("%+v", &setVal),
		fmt.Sprintf("%#v", &setVal),
	} {
		if strings.Contains(formatted, secretPlain) {
			t.Fatalf("secret leaked in formatted output: %s", formatted)
		}
		if !strings.Contains(formatted, "[REDACTED]") {
			t.Fatalf("expected [REDACTED] in formatted output: %s", formatted)
		}
	}

	// SSH: listProfiles, openTunnel (ABI out_handle precedence), closeTunnel.
	profiles, err := client.ListSSHProfiles()
	if err != nil || len(profiles.Profiles) != 1 || profiles.Profiles[0].ID != "bastion" || profiles.Profiles[0].AuthType != SSHAuthTypeAgent {
		t.Fatalf("ListSSHProfiles = %+v, err=%v", profiles, err)
	}
	tunnel, err := client.OpenSSHTunnel(SSHOpenTunnelRequest{
		ProfileID:  "bastion",
		RemoteHost: "10.0.0.12",
		RemotePort: 5432,
	})
	if err != nil || tunnel.TunnelID != "tun-1" || tunnel.LocalAddr != "127.0.0.1:54321" ||
		tunnel.LocalPort != 54321 || tunnel.Handle == 0 || tunnel.Handle == 777 {
		t.Fatalf("OpenSSHTunnel (ABI handle precedence) = %+v, err=%v", tunnel, err)
	}

	if err := client.CloseSSHTunnel(SSHCloseTunnelRequest{
		TunnelID: tunnel.TunnelID,
		Handle:   tunnel.Handle,
	}); err != nil {
		t.Fatalf("CloseSSHTunnel: %v", err)
	}
	closeTunCall := rc.calls[len(rc.calls)-1]
	if closeTunCall.service != ServiceSSH || closeTunCall.method != MethodSSHCloseTunnel {
		t.Fatalf("unexpected closeTunnel call: %+v", closeTunCall)
	}
	var decodedClose SSHCloseTunnelRequest
	if err := json.Unmarshal(closeTunCall.payload, &decodedClose); err != nil {
		t.Fatalf("decode SSHCloseTunnelRequest: %v", err)
	}
	if decodedClose.TunnelID != "tun-1" || decodedClose.Handle != tunnel.Handle {
		t.Fatalf("unexpected decoded SSHCloseTunnelRequest: %+v", decodedClose)
	}

	// InitConfig round-trip & omitempty
	cfg := InitConfig{
		PluginID: "acme.sample",
		Version:  "0.4.0",
		StageDir: "/plugins/acme.sample",
		DataDir:  "/data/acme.sample",
		CacheDir: "/cache/acme.sample",
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var decodedCfg InitConfig
	if err := json.Unmarshal(raw, &decodedCfg); err != nil {
		t.Fatal(err)
	}
	if decodedCfg != cfg {
		t.Fatalf("InitConfig round-trip mismatch: got %+v want %+v", decodedCfg, cfg)
	}
	minCfgRaw, err := json.Marshal(InitConfig{PluginID: "acme.sample", Version: "0.4.0"})
	if err != nil {
		t.Fatal(err)
	}
	if string(minCfgRaw) != `{"plugin_id":"acme.sample","version":"0.4.0"}` {
		t.Fatalf("unexpected minimal InitConfig JSON: %s", minCfgRaw)
	}
}

func TestV030BackwardCompatibilityAndV040ErrorPropagation(t *testing.T) {
	// v0.3.0 RegisterToolWindowRequest marshals cleanly without any v0.4.0 keys.
	twRaw, err := json.Marshal(RegisterToolWindowRequest{
		ID:    "acme.panel",
		Title: "Panel",
		Slot:  SlotRightTop,
		Root: ViewNode{
			Type: NodeColumn,
			Children: []ViewNode{
				{Type: NodeKV, Key: "Status", Value: "OK"},
				{Type: NodeList, Items: []ViewListItem{{ID: "i1", Title: "One"}}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"layout_mode", "icon_svg", "toolbar", "table", "tabs", "progress", "status_dot", "context_menu"} {
		if strings.Contains(string(twRaw), `"`+forbidden+`"`) {
			t.Fatalf("v0.3.0 payload unexpectedly included %q: %s", forbidden, twRaw)
		}
	}

	// v0.3.0 ShowModalDialogRequest marshals cleanly without v0.4.0 keys.
	dlgRaw, err := json.Marshal(ShowModalDialogRequest{
		ID:      "d1",
		Title:   "Confirm",
		Buttons: []ModalDialogButton{{ID: "ok", Label: "OK", Primary: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"dialog_id", "tabs", "body", "status_banner", "keep_open", "disabled"} {
		if strings.Contains(string(dlgRaw), `"`+forbidden+`"`) {
			t.Fatalf("v0.3.0 modal payload unexpectedly included %q: %s", forbidden, dlgRaw)
		}
	}

	// v0.3.0 ActionInvokeEvent and ExecuteActionRequest without Args omit "args".
	actRaw, err := json.Marshal(ActionInvokeEvent{ActionID: "a1"})
	if err != nil {
		t.Fatal(err)
	}
	if string(actRaw) != `{"action_id":"a1"}` {
		t.Fatalf("unexpected minimal ActionInvokeEvent JSON: %s", actRaw)
	}
	execRaw, err := json.Marshal(ExecuteActionRequest{ActionID: "a1"})
	if err != nil {
		t.Fatal(err)
	}
	if string(execRaw) != `{"action_id":"a1"}` {
		t.Fatalf("unexpected minimal ExecuteActionRequest JSON: %s", execRaw)
	}

	// P2-6: nil *Client and NewClient(nil) defensive checks across all v0.4.0 methods.
	for _, c := range []*Client{nil, NewClient(nil)} {
		if _, err := c.HasAction("a"); err == nil {
			t.Fatal("expected error from nil client/caller on HasAction")
		}
		if err := c.UpdateDataTable(UpdateDataTableRequest{}); err == nil {
			t.Fatal("expected error from nil client/caller on UpdateDataTable")
		}
		if _, err := c.OpenEditorTab(OpenEditorTabRequest{ID: "t"}, nil); err == nil {
			t.Fatal("expected error from nil client/caller on OpenEditorTab")
		}
		if err := c.UpdateEditorTab(UpdateEditorTabRequest{ID: "t"}); err == nil {
			t.Fatal("expected error from nil client/caller on UpdateEditorTab")
		}
		if err := c.CloseEditorTab("t"); err == nil {
			t.Fatal("expected error from nil client/caller on CloseEditorTab")
		}
		if _, err := c.OpenVirtualDocument(OpenVirtualDocumentRequest{ID: "v"}); err == nil {
			t.Fatal("expected error from nil client/caller on OpenVirtualDocument")
		}
		if _, err := c.GetDocument(GetDocumentRequest{DocumentID: "v"}); err == nil {
			t.Fatal("expected error from nil client/caller on GetDocument")
		}
		if _, err := c.SetEditorToolbar(SetEditorToolbarRequest{ID: "tb"}, nil); err == nil {
			t.Fatal("expected error from nil client/caller on SetEditorToolbar")
		}
		if _, err := c.ExecuteActionWithArgs(ExecuteActionRequest{ActionID: "a"}); err == nil {
			t.Fatal("expected error from nil client/caller on ExecuteActionWithArgs")
		}
		if err := c.UpdateModalDialog(UpdateModalDialogRequest{ID: "d"}); err == nil {
			t.Fatal("expected error from nil client/caller on UpdateModalDialog")
		}
		if err := c.CloseModalDialog("d"); err == nil {
			t.Fatal("expected error from nil client/caller on CloseModalDialog")
		}
		if _, err := c.PickFiles(PickFilesRequest{}, nil); err == nil {
			t.Fatal("expected error from nil client/caller on PickFiles")
		}
		if _, err := c.ChooseSaveDestination(ChooseSaveDestinationRequest{}, nil); err == nil {
			t.Fatal("expected error from nil client/caller on ChooseSaveDestination")
		}
		if _, err := c.SecretsAvailable(); err == nil {
			t.Fatal("expected error from nil client/caller on SecretsAvailable")
		}
		if _, err := c.SecretsGet("k"); err == nil {
			t.Fatal("expected error from nil client/caller on SecretsGet")
		}
		if err := c.SecretsSet("k", "v"); err == nil {
			t.Fatal("expected error from nil client/caller on SecretsSet")
		}
		if err := c.SecretsDelete("k"); err == nil {
			t.Fatal("expected error from nil client/caller on SecretsDelete")
		}
		if _, err := c.ListSSHProfiles(); err == nil {
			t.Fatal("expected error from nil client/caller on ListSSHProfiles")
		}
		if _, err := c.OpenSSHTunnel(SSHOpenTunnelRequest{}); err == nil {
			t.Fatal("expected error from nil client/caller on OpenSSHTunnel")
		}
		if err := c.CloseSSHTunnel(SSHCloseTunnelRequest{}); err == nil {
			t.Fatal("expected error from nil client/caller on CloseSSHTunnel")
		}
	}

	// Host error propagation & callback decode errors across new v0.4.0 methods.
	hostErr := errors.New("permission denied")
	rcErr := &recordingCaller{
		errMap: map[string]error{
			ServiceViews + "." + MethodViewUpdateDataTable:        hostErr,
			ServiceViews + "." + MethodViewOpenEditorTab:          hostErr,
			ServiceEditor + "." + MethodEditorOpenVirtualDocument: hostErr,
			ServiceSecrets + "." + MethodSecretsGet:               hostErr,
			ServiceSSH + "." + MethodSSHOpenTunnel:                hostErr,
			ServiceSSH + "." + MethodSSHCloseTunnel:               hostErr,
			ServiceUI + "." + MethodUIPickFiles:                   hostErr,
		},
	}
	errClient := NewClient(rcErr)
	if err := errClient.UpdateDataTable(UpdateDataTableRequest{}); !errors.Is(err, hostErr) {
		t.Fatalf("UpdateDataTable error = %v", err)
	}
	if _, err := errClient.OpenEditorTab(OpenEditorTabRequest{ID: "t"}, nil); !errors.Is(err, hostErr) {
		t.Fatalf("OpenEditorTab error = %v", err)
	}
	if _, err := errClient.OpenVirtualDocument(OpenVirtualDocumentRequest{ID: "v"}); !errors.Is(err, hostErr) {
		t.Fatalf("OpenVirtualDocument error = %v", err)
	}
	if _, err := errClient.SecretsGet("k"); !errors.Is(err, hostErr) {
		t.Fatalf("SecretsGet error = %v", err)
	}
	if _, err := errClient.OpenSSHTunnel(SSHOpenTunnelRequest{}); !errors.Is(err, hostErr) {
		t.Fatalf("OpenSSHTunnel error = %v", err)
	}
	if err := errClient.CloseSSHTunnel(SSHCloseTunnelRequest{}); !errors.Is(err, hostErr) {
		t.Fatalf("CloseSSHTunnel error = %v", err)
	}
	if _, err := errClient.PickFiles(PickFilesRequest{}, nil); !errors.Is(err, hostErr) {
		t.Fatalf("PickFiles error = %v", err)
	}

	// Callback invalid JSON & handler error propagation.
	cbErr := errors.New("v040 callback failed")
	rc := &recordingCaller{}
	c := NewClient(rc)
	if _, err := c.OpenEditorTab(OpenEditorTabRequest{ID: "t1"}, func(ViewEvent) error { return cbErr }); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[0].cb([]byte("{bad")); err == nil {
		t.Fatal("expected JSON decode error in OpenEditorTab callback")
	}
	if _, err := rc.calls[0].cb([]byte(`{"event_type":"closed"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected OpenEditorTab callback error propagation, got %v", err)
	}

	if _, err := c.SetEditorToolbar(SetEditorToolbarRequest{ID: "tb"}, func(ViewEvent) error { return cbErr }); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[1].cb([]byte("{bad")); err == nil {
		t.Fatal("expected JSON decode error in SetEditorToolbar callback")
	}
	if _, err := rc.calls[1].cb([]byte(`{"event_type":"toolbar"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected SetEditorToolbar callback error propagation, got %v", err)
	}

	if _, err := c.PickFiles(PickFilesRequest{}, func(PickFilesResult) error { return cbErr }); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[2].cb([]byte("{bad")); err == nil {
		t.Fatal("expected JSON decode error in PickFiles callback")
	}
	if _, err := rc.calls[2].cb([]byte(`{"cancelled":true}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected PickFiles callback error propagation, got %v", err)
	}

	if _, err := c.ChooseSaveDestination(ChooseSaveDestinationRequest{}, func(ChooseSaveDestinationResult) error { return cbErr }); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[3].cb([]byte("{bad")); err == nil {
		t.Fatal("expected JSON decode error in ChooseSaveDestination callback")
	}
	if _, err := rc.calls[3].cb([]byte(`{"cancelled":true}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected ChooseSaveDestination callback error propagation, got %v", err)
	}
}
