package pluginapi

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type recordedCall struct {
	service string
	method  string
	payload []byte
	cb      CallbackHandler
}

type recordingCaller struct {
	calls   []recordedCall
	respMap map[string][]byte
	errMap  map[string]error
	nextH   Handle
}

func (r *recordingCaller) InvokeHost(service, method string, payload []byte, cb CallbackHandler) (Handle, []byte, error) {
	key := service + "." + method
	r.calls = append(r.calls, recordedCall{
		service: service,
		method:  method,
		payload: append([]byte(nil), payload...),
		cb:      cb,
	})
	if err := r.errMap[key]; err != nil {
		return 0, nil, err
	}
	r.nextH++
	return r.nextH, r.respMap[key], nil
}

func TestWorkspaceServiceClientAndJSON(t *testing.T) {
	infoOut, _ := json.Marshal(WorkspaceInfoResponse{
		HasProject:  true,
		ProjectRoot: "/repo/demo",
		Trusted:     true,
		OpenDocuments: []WorkspaceDocumentInfo{
			{ID: "doc-1", Path: "src/main/java/UserMapper.java", LanguageID: "java", Version: 3, Dirty: true},
		},
		ActiveDocumentID: "doc-1",
	})
	findOut, _ := json.Marshal(WorkspaceFindFilesResponse{
		Files:     []string{"src/main/java/UserMapper.java", "src/main/resources/mapper/UserMapper.xml"},
		Truncated: false,
	})
	readOut, _ := json.Marshal(WorkspaceReadFileResponse{
		Path:       "src/main/java/UserMapper.java",
		Text:       "public interface UserMapper {}",
		Version:    3,
		FromBuffer: true,
	})
	applyOut, _ := json.Marshal(ApplyWorkspaceEditResponse{
		Applied:       true,
		ModifiedFiles: []string{"src/main/resources/mapper/UserMapper.xml"},
		CreatedFiles:  []string{"src/main/resources/mapper/OrderMapper.xml"},
	})

	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceWorkspace + "." + MethodWorkspaceInfo:               infoOut,
			ServiceWorkspace + "." + MethodWorkspaceFindFiles:          findOut,
			ServiceWorkspace + "." + MethodWorkspaceReadFile:           readOut,
			ServiceWorkspace + "." + MethodWorkspaceApplyWorkspaceEdit: applyOut,
		},
	}
	client := NewClient(rc)

	// 1. info
	info, err := client.WorkspaceInfo()
	if err != nil {
		t.Fatalf("WorkspaceInfo: %v", err)
	}
	if !info.HasProject || info.ProjectRoot != "/repo/demo" || !info.Trusted || len(info.OpenDocuments) != 1 || info.ActiveDocumentID != "doc-1" {
		t.Fatalf("unexpected WorkspaceInfo: %+v", info)
	}

	// 2. findFiles
	found, err := client.FindWorkspaceFiles(WorkspaceFindFilesRequest{
		IncludeGlobs: []string{"**/*.java", "**/*.xml"},
		ExcludeGlobs: []string{"target/**"},
		MaxResults:   5000,
	})
	if err != nil {
		t.Fatalf("FindWorkspaceFiles: %v", err)
	}
	if len(found.Files) != 2 || found.Truncated {
		t.Fatalf("unexpected FindWorkspaceFiles: %+v", found)
	}
	var decodedFind WorkspaceFindFilesRequest
	if err := json.Unmarshal(rc.calls[1].payload, &decodedFind); err != nil {
		t.Fatalf("decode findFiles request: %v", err)
	}
	if len(decodedFind.IncludeGlobs) != 2 || decodedFind.MaxResults != 5000 {
		t.Fatalf("unexpected findFiles request payload: %+v", decodedFind)
	}

	// 3. readFile
	readResp, err := client.ReadWorkspaceFile(WorkspaceReadFileRequest{
		Path:         "src/main/java/UserMapper.java",
		PreferBuffer: true,
		MaxBytes:     1 << 20,
	})
	if err != nil {
		t.Fatalf("ReadWorkspaceFile: %v", err)
	}
	if !readResp.FromBuffer || readResp.Version != 3 || !strings.Contains(readResp.Text, "UserMapper") {
		t.Fatalf("unexpected ReadWorkspaceFile: %+v", readResp)
	}

	// 4. applyWorkspaceEdit
	applyResp, err := client.ApplyWorkspaceEdit(ApplyWorkspaceEditRequest{
		Title:     "Generate XML Statement",
		OpenFirst: true,
		CreateFiles: []WorkspaceCreateFile{
			{Path: "src/main/resources/mapper/OrderMapper.xml", Text: "<mapper/>", OverwriteIfEmpty: true},
		},
		Edits: map[string][]LanguageTextEdit{
			"src/main/resources/mapper/UserMapper.xml": {
				{StartLine: 5, StartColumn: 0, EndLine: 5, EndColumn: 0, NewText: "  <select id=\"findById\"/>\n"},
			},
		},
	})
	if err != nil {
		t.Fatalf("ApplyWorkspaceEdit: %v", err)
	}
	if !applyResp.Applied || len(applyResp.ModifiedFiles) != 1 || len(applyResp.CreatedFiles) != 1 {
		t.Fatalf("unexpected ApplyWorkspaceEdit: %+v", applyResp)
	}

	// 5. subscribeEvents
	var received []WorkspaceEvent
	h, err := client.SubscribeWorkspaceEvents(SubscribeWorkspaceEventsRequest{
		Events:           []string{WorkspaceEventProjectOpened, WorkspaceEventDocumentChanged, WorkspaceEventDocumentSaved},
		ChangeDebounceMs: 250,
	}, func(ev WorkspaceEvent) error {
		received = append(received, ev)
		return nil
	})
	if err != nil {
		t.Fatalf("SubscribeWorkspaceEvents: %v", err)
	}
	if h == 0 {
		t.Fatal("expected non-zero subscription handle")
	}
	subCall := rc.calls[len(rc.calls)-1]
	if subCall.service != ServiceWorkspace || subCall.method != MethodWorkspaceSubscribeEvents || subCall.cb == nil {
		t.Fatalf("unexpected subscribeEvents call: %+v", subCall)
	}
	evBytes, _ := json.Marshal(WorkspaceEvent{
		Event:       WorkspaceEventDocumentChanged,
		ProjectRoot: "/repo/demo",
		Trusted:     true,
		Document: &WorkspaceEventDocument{
			ID:          "doc-1",
			Path:        "src/main/java/UserMapper.java",
			LanguageID:  "java",
			Version:     4,
			Dirty:       true,
			TextOmitted: true,
		},
	})
	if _, err := subCall.cb(evBytes); err != nil {
		t.Fatalf("workspace event callback: %v", err)
	}
	if len(received) != 1 || received[0].Event != WorkspaceEventDocumentChanged || received[0].Document == nil || received[0].Document.Version != 4 || !received[0].Document.TextOmitted {
		t.Fatalf("unexpected received workspace events: %+v", received)
	}
}

func TestEditorNavigationAndGutterMarkers(t *testing.T) {
	openOut, _ := json.Marshal(OpenLocationResponse{Opened: true})
	showOut, _ := json.Marshal(ShowLocationsResponse{Shown: true})

	rc := &recordingCaller{
		respMap: map[string][]byte{
			ServiceEditor + "." + MethodEditorOpenLocation:  openOut,
			ServiceEditor + "." + MethodEditorShowLocations: showOut,
		},
	}
	client := NewClient(rc)

	openResp, err := client.OpenLocation(OpenLocationRequest{
		Path:   "src/main/resources/mapper/UserMapper.xml",
		Line:   12,
		Column: 4,
		Focus:  true,
	})
	if err != nil || !openResp.Opened {
		t.Fatalf("OpenLocation = %+v, err=%v", openResp, err)
	}

	showResp, err := client.ShowLocations(ShowLocationsRequest{
		Title: "Mapper XML Targets",
		Locations: []EditorLocation{
			{Path: "module-a/src/main/resources/mapper/UserMapper.xml", Line: 8, Column: 2, Label: "module-a: findById"},
			{Path: "module-b/src/main/resources/mapper/UserMapper.xml", Line: 10, Column: 2, Label: "module-b: findById"},
		},
	})
	if err != nil || !showResp.Shown {
		t.Fatalf("ShowLocations = %+v, err=%v", showResp, err)
	}

	// SetGutterMarkers with custom SVG + multi-target navigation + click callback.
	var clicked GutterMarkerClickEvent
	h, err := client.SetGutterMarkers(SetGutterMarkersRequest{
		Namespace: "mybatisx.navigation",
		Path:      "src/main/java/UserMapper.java",
		Markers: []GutterMarker{
			{
				ID:          "stmt:findById",
				Line:        14,
				IconSVG:     `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`,
				IconSVGDark: `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="#fff"/></svg>`,
				Tooltip:     "Jump to UserMapper.xml#findById",
				Group:       "mybatisx",
				Targets: []EditorLocation{
					{Path: "src/main/resources/mapper/UserMapper.xml", Line: 12, Column: 4, Label: "findById"},
				},
				Payload: "findById",
			},
		},
	}, func(ev GutterMarkerClickEvent) error {
		clicked = ev
		return nil
	})
	if err != nil || h == 0 {
		t.Fatalf("SetGutterMarkers = h=%d, err=%v", h, err)
	}

	gutterCall := rc.calls[len(rc.calls)-1]
	if gutterCall.service != ServiceEditor || gutterCall.method != MethodEditorSetGutterMarkers || gutterCall.cb == nil {
		t.Fatalf("unexpected gutter call: %+v", gutterCall)
	}
	var decodedReq SetGutterMarkersRequest
	if err := json.Unmarshal(gutterCall.payload, &decodedReq); err != nil {
		t.Fatalf("decode gutter request: %v", err)
	}
	if len(decodedReq.Markers) != 1 || decodedReq.Markers[0].IconSVG == "" || len(decodedReq.Markers[0].Targets) != 1 {
		t.Fatalf("unexpected gutter payload: %+v", decodedReq)
	}

	clickIn, _ := json.Marshal(GutterMarkerClickEvent{
		Namespace: "mybatisx.navigation",
		Path:      "src/main/java/UserMapper.java",
		MarkerID:  "stmt:findById",
		Line:      14,
		Payload:   "findById",
	})
	if _, err := gutterCall.cb(clickIn); err != nil {
		t.Fatalf("gutter click callback: %v", err)
	}
	if clicked.MarkerID != "stmt:findById" || clicked.Line != 14 || clicked.Payload != "findById" {
		t.Fatalf("unexpected clicked event: %+v", clicked)
	}

	// SetGutterMarkers with nil callback (host-only target navigation or clearing markers).
	h2, err := client.SetGutterMarkers(SetGutterMarkersRequest{
		Namespace: "mybatisx.navigation",
		Path:      "src/main/java/UserMapper.java",
	}, nil)
	if err != nil || h2 == 0 {
		t.Fatalf("SetGutterMarkers clear = h=%d, err=%v", h2, err)
	}
	if rc.calls[len(rc.calls)-1].cb != nil {
		t.Fatal("expected nil callback when onClick is nil")
	}
}

func TestLanguageProvidersAndRenameModeCompatibility(t *testing.T) {
	rc := &recordingCaller{}
	client := NewClient(rc)

	// 1. Definition Provider
	defH, err := client.RegisterDefinitionProvider(RegisterDefinitionProviderRequest{
		ID:        "mybatisx.def",
		Languages: []string{"java", "kotlin", "xml"},
		Priority:  10,
	}, func(req DefinitionProviderRequest) (DefinitionProviderResponse, error) {
		return DefinitionProviderResponse{
			Handled: true,
			SourceRange: &EditorRange{
				Start: EditorPosition{Line: req.Line, Column: 10},
				End:   EditorPosition{Line: req.Line, Column: 18},
			},
			Locations: []EditorLocation{
				{Path: "src/main/resources/mapper/UserMapper.xml", Line: 20, Column: 4, Label: "findById"},
			},
		}, nil
	})
	if err != nil || defH == 0 {
		t.Fatalf("RegisterDefinitionProvider = h=%d, err=%v", defH, err)
	}
	defIn, _ := json.Marshal(DefinitionProviderRequest{
		Path:       "src/main/java/UserMapper.java",
		LanguageID: "java",
		Version:    2,
		Line:       15,
		Column:     12,
		Text:       "User findById(Long id);",
		HoverOnly:  true,
	})
	defOut, err := rc.calls[0].cb(defIn)
	if err != nil {
		t.Fatalf("definition callback: %v", err)
	}
	var defResp DefinitionProviderResponse
	if err := json.Unmarshal(defOut, &defResp); err != nil {
		t.Fatalf("decode defResp: %v", err)
	}
	if !defResp.Handled || defResp.SourceRange == nil || len(defResp.Locations) != 1 || defResp.Locations[0].Line != 20 {
		t.Fatalf("unexpected defResp: %+v", defResp)
	}

	// 2. Completion Provider
	compH, err := client.RegisterCompletionProvider(RegisterCompletionProviderRequest{
		ID:                "mybatisx.completion",
		Languages:         []string{"xml", "java"},
		TriggerCharacters: []string{"#", "$", ".", `"`, "<"},
	}, func(req CompletionProviderRequest) (CompletionProviderResponse, error) {
		return CompletionProviderResponse{
			Items: []CompletionItem{
				{
					Label:         "userId",
					Detail:        "@Param(\"userId\") Long",
					Documentation: "Parameter from UserMapper.findById",
					Kind:          "variable",
					InsertText:    "userId",
					FilterText:    "userId",
					SortText:      "0001",
					ReplaceRange: &EditorRange{
						Start: EditorPosition{Line: req.Line, Column: req.Column - len(req.Query)},
						End:   EditorPosition{Line: req.Line, Column: req.Column},
					},
					AdditionalEdits: []LanguageTextEdit{
						{StartLine: 0, StartColumn: 0, EndLine: 0, EndColumn: 0, NewText: ""},
					},
					Data: "param:userId",
				},
			},
			IsIncomplete: false,
		}, nil
	})
	if err != nil || compH == 0 {
		t.Fatalf("RegisterCompletionProvider = h=%d, err=%v", compH, err)
	}
	compIn, _ := json.Marshal(CompletionProviderRequest{
		Path:        "src/main/resources/mapper/UserMapper.xml",
		LanguageID:  "xml",
		Version:     5,
		Line:        9,
		Column:      30,
		Query:       "us",
		TriggerKind: CompletionTriggerTyping,
		Text:        "SELECT * FROM t_user WHERE id = #{us}",
	})
	compOut, err := rc.calls[1].cb(compIn)
	if err != nil {
		t.Fatalf("completion callback: %v", err)
	}
	var compResp CompletionProviderResponse
	if err := json.Unmarshal(compOut, &compResp); err != nil {
		t.Fatalf("decode compResp: %v", err)
	}
	if len(compResp.Items) != 1 || compResp.Items[0].Label != "userId" || compResp.Items[0].ReplaceRange == nil || len(compResp.Items[0].AdditionalEdits) != 1 {
		t.Fatalf("unexpected compResp: %+v", compResp)
	}

	// 3. Code Action Provider (provide + execute phases)
	caH, err := client.RegisterCodeActionProvider(RegisterCodeActionProviderRequest{
		ID:        "mybatisx.codeactions",
		Languages: []string{"java", "kotlin", "xml"},
		Kinds:     []string{CodeActionKindQuickFix, CodeActionKindRefactor},
	}, func(req CodeActionProviderRequest) (CodeActionProviderResponse, error) {
		if req.Phase == CodeActionPhaseExecute {
			return CodeActionProviderResponse{
				ExecuteEdit: &WorkspaceEdit{
					CreateFiles: []WorkspaceCreateFile{
						{Path: "src/main/resources/mapper/UserMapper.xml", Text: "<mapper namespace=\"demo.UserMapper\"/>\n"},
					},
				},
				Message: "Created UserMapper.xml",
			}, nil
		}
		return CodeActionProviderResponse{
			Actions: []CodeAction{
				{
					ID:        "mybatisx.generateStatement",
					Title:     "Generate XML statement for findById",
					Kind:      CodeActionKindQuickFix,
					Preferred: true,
					Edit: &WorkspaceEdit{
						Edits: map[string][]LanguageTextEdit{
							"src/main/resources/mapper/UserMapper.xml": {
								{StartLine: 4, StartColumn: 0, EndLine: 4, EndColumn: 0, NewText: "  <select id=\"findById\"/>\n"},
							},
						},
					},
				},
				{
					ID:             "mybatisx.createMapperXml",
					Title:          "Create Mapper XML...",
					Kind:           CodeActionKindQuickFix,
					CommandPayload: `{"mapper":"demo.UserMapper"}`,
				},
			},
		}, nil
	})
	if err != nil || caH == 0 {
		t.Fatalf("RegisterCodeActionProvider = h=%d, err=%v", caH, err)
	}

	provideIn, _ := json.Marshal(CodeActionProviderRequest{
		Phase:      CodeActionPhaseProvide,
		Path:       "src/main/java/UserMapper.java",
		LanguageID: "java",
		Version:    1,
		Range:      EditorRange{Start: EditorPosition{Line: 10, Column: 4}, End: EditorPosition{Line: 10, Column: 12}},
		Diagnostics: []EditorDiagnostic{
			{Code: "mybatisx.missingStatement", Severity: "error", Message: "Statement not defined in mapper XML"},
		},
	})
	provideOut, err := rc.calls[2].cb(provideIn)
	if err != nil {
		t.Fatalf("code action provide callback: %v", err)
	}
	var provideResp CodeActionProviderResponse
	if err := json.Unmarshal(provideOut, &provideResp); err != nil {
		t.Fatalf("decode provideResp: %v", err)
	}
	if len(provideResp.Actions) != 2 || !provideResp.Actions[0].Preferred || provideResp.Actions[0].Edit == nil || provideResp.Actions[1].CommandPayload == "" {
		t.Fatalf("unexpected provideResp: %+v", provideResp)
	}

	execIn, _ := json.Marshal(CodeActionProviderRequest{
		Phase:          CodeActionPhaseExecute,
		Path:           "src/main/java/UserMapper.java",
		LanguageID:     "java",
		ActionID:       "mybatisx.createMapperXml",
		CommandPayload: `{"mapper":"demo.UserMapper"}`,
	})
	execOut, err := rc.calls[2].cb(execIn)
	if err != nil {
		t.Fatalf("code action execute callback: %v", err)
	}
	var execResp CodeActionProviderResponse
	if err := json.Unmarshal(execOut, &execResp); err != nil {
		t.Fatalf("decode execResp: %v", err)
	}
	if execResp.ExecuteEdit == nil || len(execResp.ExecuteEdit.CreateFiles) != 1 || execResp.Message != "Created UserMapper.xml" {
		t.Fatalf("unexpected execResp: %+v", execResp)
	}

	// 4. RenameProviderResponse Mode backward compatibility & omitempty
	legacyRaw, err := json.Marshal(RenameProviderResponse{Handled: true})
	if err != nil {
		t.Fatalf("marshal legacy rename resp: %v", err)
	}
	if strings.Contains(string(legacyRaw), `"mode"`) {
		t.Fatalf("expected empty Mode to be omitted for backward compatibility, got %s", legacyRaw)
	}
	var decodedLegacy RenameProviderResponse
	if err := json.Unmarshal([]byte(`{"handled":true,"edits":{"a.xml":[{"start_line":1,"start_column":2,"end_line":1,"end_column":5,"new_text":"bar"}]}}`), &decodedLegacy); err != nil {
		t.Fatalf("unmarshal legacy rename json: %v", err)
	}
	if !decodedLegacy.Handled || decodedLegacy.Mode != "" || len(decodedLegacy.Edits["a.xml"]) != 1 {
		t.Fatalf("unexpected decodedLegacy: %+v", decodedLegacy)
	}

	augRaw, err := json.Marshal(RenameProviderResponse{
		Handled: true,
		Mode:    RenameModeAugment,
		Edits: map[string][]LanguageTextEdit{
			"src/main/resources/mapper/UserMapper.xml": {
				{StartLine: 3, StartColumn: 14, EndLine: 3, EndColumn: 22, NewText: "selectUserById"},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal augment rename resp: %v", err)
	}
	if !strings.Contains(string(augRaw), `"mode":"augment"`) {
		t.Fatalf("expected mode=augment in JSON, got %s", augRaw)
	}
	var decodedAug RenameProviderResponse
	if err := json.Unmarshal(augRaw, &decodedAug); err != nil {
		t.Fatalf("unmarshal augment rename json: %v", err)
	}
	if decodedAug.Mode != RenameModeAugment || !decodedAug.Handled {
		t.Fatalf("unexpected decodedAug: %+v", decodedAug)
	}
}

func TestPhase1ClientErrorsAndOmitEmpty(t *testing.T) {
	// Nil client / nil caller errors
	var nilClient *Client
	if _, err := nilClient.WorkspaceInfo(); err == nil {
		t.Fatal("expected error from nil client")
	}
	emptyClient := NewClient(nil)
	if _, err := emptyClient.OpenLocation(OpenLocationRequest{Path: "a.java"}); err == nil {
		t.Fatal("expected error from nil caller")
	}

	// Host error propagation & invalid response JSON decoding
	hostErr := errors.New("host denied")
	rc := &recordingCaller{
		errMap: map[string]error{
			ServiceWorkspace + "." + MethodWorkspaceReadFile: hostErr,
		},
		respMap: map[string][]byte{
			ServiceWorkspace + "." + MethodWorkspaceInfo: []byte("{invalid-json"),
		},
	}
	client := NewClient(rc)
	if _, err := client.ReadWorkspaceFile(WorkspaceReadFileRequest{Path: "../escape"}); !errors.Is(err, hostErr) {
		t.Fatalf("expected host error propagation, got %v", err)
	}
	if _, err := client.WorkspaceInfo(); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error for invalid host response, got %v", err)
	}

	// Callback decode errors & handler error propagation
	cbErr := errors.New("plugin handler failed")
	rc2 := &recordingCaller{}
	c2 := NewClient(rc2)
	_, err := c2.RegisterDefinitionProvider(RegisterDefinitionProviderRequest{ID: "d", Languages: []string{"java"}},
		func(DefinitionProviderRequest) (DefinitionProviderResponse, error) {
			return DefinitionProviderResponse{}, cbErr
		})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rc2.calls[0].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in definition callback")
	}
	if _, err := rc2.calls[0].cb([]byte(`{"path":"A.java"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected callback error propagation, got %v", err)
	}

	_, err = c2.RegisterCompletionProvider(RegisterCompletionProviderRequest{ID: "c", Languages: []string{"xml"}},
		func(CompletionProviderRequest) (CompletionProviderResponse, error) {
			return CompletionProviderResponse{}, cbErr
		})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rc2.calls[1].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in completion callback")
	}
	if _, err := rc2.calls[1].cb([]byte(`{"path":"A.xml"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected completion callback error propagation, got %v", err)
	}

	_, err = c2.RegisterCodeActionProvider(RegisterCodeActionProviderRequest{ID: "ca", Languages: []string{"java"}},
		func(CodeActionProviderRequest) (CodeActionProviderResponse, error) {
			return CodeActionProviderResponse{}, cbErr
		})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rc2.calls[2].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in code action callback")
	}
	if _, err := rc2.calls[2].cb([]byte(`{"path":"A.java"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected code action callback error propagation, got %v", err)
	}

	_, err = c2.SetGutterMarkers(SetGutterMarkersRequest{Namespace: "ns", Path: "A.java"},
		func(GutterMarkerClickEvent) error { return cbErr })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rc2.calls[3].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in gutter callback")
	}
	if _, err := rc2.calls[3].cb([]byte(`{"marker_id":"m1"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected gutter callback error propagation, got %v", err)
	}

	_, err = c2.SubscribeWorkspaceEvents(SubscribeWorkspaceEventsRequest{},
		func(WorkspaceEvent) error { return cbErr })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rc2.calls[4].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in workspace events callback")
	}
	if _, err := rc2.calls[4].cb([]byte(`{"event":"project_opened"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected workspace events callback error propagation, got %v", err)
	}

	// Verify omitempty on minimal structs produces compact JSON
	locRaw, err := json.Marshal(EditorLocation{Path: "a.java", Line: 3})
	if err != nil {
		t.Fatal(err)
	}
	if string(locRaw) != `{"path":"a.java","line":3}` {
		t.Fatalf("unexpected minimal EditorLocation JSON: %s", locRaw)
	}
	markerRaw, err := json.Marshal(GutterMarker{ID: "m1", Line: 1})
	if err != nil {
		t.Fatal(err)
	}
	if string(markerRaw) != `{"id":"m1","line":1}` {
		t.Fatalf("unexpected minimal GutterMarker JSON: %s", markerRaw)
	}
}
