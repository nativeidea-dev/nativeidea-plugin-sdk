package pluginapi

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

func TestViewsV040RichNodesDataTableAndEditorTabs(t *testing.T) {
	openTabResp, _ := json.Marshal(OpenEditorTabResponse{ID: "tab.grid.1"})
	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceViews + "." + MethodViewsOpenEditorTab: openTabResp,
		},
	}
	client := NewClient(rc)

	// 1. RegisterToolWindow with LayoutMode, SVG icons, Toolbar, and rich tree + split + tabs + datatable + controls.
	var receivedEvents []ViewEvent
	h, err := client.RegisterToolWindow(RegisterToolWindowRequest{
		ID:          "acme.explorer",
		Title:       "Explorer",
		Slot:        SlotLeftTop,
		IconSVG:     `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`,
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
		decodedTW.Root.Type != NodeSplit || decodedTW.Root.First == nil || decodedTW.Root.Second == nil {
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

	// Nil Row/Column must be omitted from JSON.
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
	if strings.Contains(string(sortEvBytes), `"row"`) || strings.Contains(string(sortEvBytes), `"column"`) {
		t.Fatalf("expected nil row/column to be omitted, got %s", sortEvBytes)
	}

	// 2. UpdateToolWindow with v0.4.0 fields.
	if err := client.UpdateToolWindow(UpdateToolWindowRequest{
		ID:         "acme.explorer",
		LayoutMode: LayoutModeFill,
		Toolbar:    []ViewToolbarItem{{ID: "refresh", Kind: ToolbarItemButton, Label: "Refresh"}},
		Root:       ViewNode{Type: NodeSpinner, Text: "Refreshing..."},
	}); err != nil {
		t.Fatalf("UpdateToolWindow: %v", err)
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
	if updDTCall.service != ServiceViews || updDTCall.method != MethodViewsUpdateDataTable {
		t.Fatalf("unexpected updateDataTable call: %+v", updDTCall)
	}

	// 4. OpenEditorTab, UpdateEditorTab, CloseEditorTab.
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
	if tabResp.ID != "tab.grid.1" || tabResp.Handle == 0 {
		t.Fatalf("unexpected OpenEditorTabResponse: %+v", tabResp)
	}
	openTabCall := rc.calls[len(rc.calls)-1]
	if openTabCall.service != ServiceViews || openTabCall.method != MethodViewsOpenEditorTab || openTabCall.cb == nil {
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

	if err := client.UpdateEditorTab(UpdateEditorTabRequest{
		ID:       "tab.grid.1",
		Title:    "users (saved)",
		Dirty:    boolPtr(false),
		Subtitle: "public.users",
	}); err != nil {
		t.Fatalf("UpdateEditorTab: %v", err)
	}
	updTabCall := rc.calls[len(rc.calls)-1]
	if updTabCall.service != ServiceViews || updTabCall.method != MethodViewsUpdateEditorTab || !strings.Contains(string(updTabCall.payload), `"dirty":false`) {
		t.Fatalf("unexpected updateEditorTab call: %s", updTabCall.payload)
	}

	if err := client.CloseEditorTab("tab.grid.1"); err != nil {
		t.Fatalf("CloseEditorTab: %v", err)
	}
	closeTabCall := rc.calls[len(rc.calls)-1]
	if closeTabCall.service != ServiceViews || closeTabCall.method != MethodViewsCloseEditorTab || string(closeTabCall.payload) != `{"id":"tab.grid.1"}` {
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
			ServiceActions + "." + MethodActionsHas:               hasActOut,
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

	// 1. ShowModalDialog with Tabs, Body, StatusBanner, KeepOpen button, DialogID.
	var modalRes ModalDialogResult
	h, err := client.ShowModalDialog(ShowModalDialogRequest{
		ID:       "conn.dialog",
		DialogID: "conn.dialog.1",
		Title:    "Configure Profile",
		Width:    560,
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
		modalRes = res
		return nil
	})
	if err != nil || h == 0 {
		t.Fatalf("ShowModalDialog = h=%d err=%v", h, err)
	}
	var decodedModal ShowModalDialogRequest
	if err := json.Unmarshal(rc.calls[0].payload, &decodedModal); err != nil {
		t.Fatalf("decode ShowModalDialogRequest: %v", err)
	}
	if decodedModal.DialogID != "conn.dialog.1" || len(decodedModal.Tabs) != 2 ||
		decodedModal.StatusBanner == nil || !decodedModal.StatusBanner.Loading ||
		!decodedModal.Buttons[0].KeepOpen || !decodedModal.Buttons[1].Disabled {
		t.Fatalf("unexpected ShowModalDialogRequest: %+v", decodedModal)
	}
	resIn, _ := json.Marshal(ModalDialogResult{DialogID: "conn.dialog.1", ButtonID: "test", Values: map[string]any{"host": "127.0.0.1"}})
	if _, err := rc.calls[0].cb(resIn); err != nil {
		t.Fatalf("modal callback: %v", err)
	}
	if modalRes.DialogID != "conn.dialog.1" || modalRes.ButtonID != "test" {
		t.Fatalf("unexpected modalRes: %+v", modalRes)
	}

	// 2. UpdateModalDialog & CloseModalDialog
	if err := client.UpdateModalDialog(UpdateModalDialogRequest{
		DialogID: "conn.dialog.1",
		Title:    "Configure Profile (Verified)",
		StatusBanner: &ModalStatusBanner{
			Severity: SeveritySuccess,
			Text:     "Connected in 12ms",
		},
		FieldValues:    map[string]any{"host": "127.0.0.1"},
		FieldDisabled:  map[string]bool{"host": false},
		ButtonDisabled: map[string]bool{"save": false},
	}); err != nil {
		t.Fatalf("UpdateModalDialog: %v", err)
	}
	if rc.calls[1].service != ServiceUI || rc.calls[1].method != MethodUIUpdateModalDialog {
		t.Fatalf("unexpected updateModalDialog call: %+v", rc.calls[1])
	}

	if err := client.CloseModalDialog("conn.dialog.1"); err != nil {
		t.Fatalf("CloseModalDialog: %v", err)
	}
	if rc.calls[2].service != ServiceUI || rc.calls[2].method != MethodUICloseModalDialog || string(rc.calls[2].payload) != `{"dialog_id":"conn.dialog.1"}` {
		t.Fatalf("unexpected closeModalDialog call: %+v %s", rc.calls[2], rc.calls[2].payload)
	}

	// 3. PickFiles
	var pickRes PickFilesResult
	pickH, err := client.PickFiles(PickFilesRequest{
		Title:    "Select Certificate",
		Filters:  []FileDialogFilter{{Name: "PEM Files", Extensions: []string{"pem", "crt"}}},
		Multiple: true,
		StartDir: "/workspace",
	}, func(res PickFilesResult) error {
		pickRes = res
		return nil
	})
	if err != nil || pickH == 0 {
		t.Fatalf("PickFiles = h=%d err=%v", pickH, err)
	}
	pickCall := rc.calls[3]
	if pickCall.service != ServiceUI || pickCall.method != MethodUIPickFiles || pickCall.cb == nil {
		t.Fatalf("unexpected pickFiles call: %+v", pickCall)
	}
	pickBytes, _ := json.Marshal(PickFilesResult{Paths: []string{"/workspace/ca.pem"}})
	if _, err := pickCall.cb(pickBytes); err != nil {
		t.Fatalf("pickFiles callback: %v", err)
	}
	if pickRes.Cancelled || len(pickRes.Paths) != 1 || pickRes.Paths[0] != "/workspace/ca.pem" {
		t.Fatalf("unexpected pickRes: %+v", pickRes)
	}

	// 4. ChooseSaveDestination
	var saveRes ChooseSaveDestinationResult
	saveH, err := client.ChooseSaveDestination(ChooseSaveDestinationRequest{
		Title:       "Export CSV",
		DefaultName: "export.csv",
		Filters:     []FileDialogFilter{{Name: "CSV", Extensions: []string{"csv"}}},
	}, func(res ChooseSaveDestinationResult) error {
		saveRes = res
		return nil
	})
	if err != nil || saveH == 0 {
		t.Fatalf("ChooseSaveDestination = h=%d err=%v", saveH, err)
	}
	saveCall := rc.calls[4]
	if saveCall.service != ServiceUI || saveCall.method != MethodUIChooseSaveDestination || saveCall.cb == nil {
		t.Fatalf("unexpected chooseSaveDestination call: %+v", saveCall)
	}
	saveBytes, _ := json.Marshal(ChooseSaveDestinationResult{Path: "/workspace/export.csv"})
	if _, err := saveCall.cb(saveBytes); err != nil {
		t.Fatalf("chooseSaveDestination callback: %v", err)
	}
	if saveRes.Cancelled || saveRes.Path != "/workspace/export.csv" {
		t.Fatalf("unexpected saveRes: %+v", saveRes)
	}
}

func TestSecretsSSHAndInitConfig(t *testing.T) {
	availOut, _ := json.Marshal(SecretsAvailableResponse{Available: true})
	getOut, _ := json.Marshal(SecretsGetResponse{Value: "s3cr3t", Found: true})
	profilesOut, _ := json.Marshal(SSHListProfilesResponse{
		Profiles: []SSHProfileInfo{
			{ID: "bastion", Name: "Prod Bastion", Host: "bastion.example.com", Port: 22, User: "ops", AuthType: "agent"},
		},
	})
	tunnelOut, _ := json.Marshal(SSHOpenTunnelResponse{
		LocalAddr: "127.0.0.1:54321",
		LocalHost: "127.0.0.1",
		LocalPort: 54321,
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
	if err := client.SecretsDelete("profile:1:password"); err != nil {
		t.Fatalf("SecretsDelete: %v", err)
	}

	// SSH
	profiles, err := client.ListSSHProfiles()
	if err != nil || len(profiles.Profiles) != 1 || profiles.Profiles[0].ID != "bastion" || profiles.Profiles[0].AuthType != "agent" {
		t.Fatalf("ListSSHProfiles = %+v, err=%v", profiles, err)
	}
	tunnel, err := client.OpenSSHTunnel(SSHOpenTunnelRequest{
		ProfileID:  "bastion",
		RemoteHost: "10.0.0.12",
		RemotePort: 5432,
	})
	if err != nil || tunnel.LocalAddr != "127.0.0.1:54321" || tunnel.LocalPort != 54321 || tunnel.Handle == 0 {
		t.Fatalf("OpenSSHTunnel = %+v, err=%v", tunnel, err)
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

	// Host error propagation & callback decode errors across new v0.4.0 methods.
	hostErr := errors.New("permission denied")
	rcErr := &recordingCaller{
		errMap: map[string]error{
			ServiceViews + "." + MethodViewsUpdateDataTable:       hostErr,
			ServiceViews + "." + MethodViewsOpenEditorTab:         hostErr,
			ServiceEditor + "." + MethodEditorOpenVirtualDocument: hostErr,
			ServiceSecrets + "." + MethodSecretsGet:               hostErr,
			ServiceSSH + "." + MethodSSHOpenTunnel:                hostErr,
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
