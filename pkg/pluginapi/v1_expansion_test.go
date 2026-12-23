package pluginapi

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fakeCaller struct {
	calls    []string
	handlers map[string]CallbackHandler
}

func (f *fakeCaller) InvokeHost(service, method string, payload []byte, cb CallbackHandler) (Handle, []byte, error) {
	key := service + "." + method
	f.calls = append(f.calls, key)
	if cb != nil {
		if f.handlers == nil {
			f.handlers = make(map[string]CallbackHandler)
		}
		f.handlers[key] = cb
	}
	switch key {
	case ServiceVCS + "." + MethodVCSListBranches:
		out, _ := json.Marshal(ListVCSBranchesResponse{
			ProjectPath: "/proj",
			Branches:    []VCSBranchInfo{{Name: "main", FullName: "refs/heads/main", Kind: "local", IsCurrent: true}},
		})
		return 1, out, nil
	}
	return Handle(len(f.calls)), nil, nil
}

func TestPluginAPIV1ExpansionSDKAndNoDatabaseServices(t *testing.T) {
	services := []string{
		ServiceActions, ServiceViews, ServiceThemes, ServiceSettings,
		ServiceNotifications, ServiceEditor, ServiceWorkspace, ServiceProjectView,
		ServiceVCS, ServiceTasks, ServiceLanguages, ServiceUI,
		ServiceSecrets, ServiceSSH,
	}
	for _, svc := range services {
		if strings.Contains(strings.ToLower(svc), "database") || strings.Contains(strings.ToLower(svc), "sql") {
			t.Fatalf("unexpected database service exposed: %q", svc)
		}
	}

	fc := &fakeCaller{}
	c := NewClient(fc)

	if _, err := c.RegisterProjectViewPane(RegisterProjectViewPaneRequest{
		ID: "custom.pane", Title: "Custom Pane", Items: []ProjectViewNode{{ID: "n1", Label: "Root"}},
	}, func(ev ProjectViewEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := c.UpdateProjectViewPane(UpdateProjectViewPaneRequest{ID: "custom.pane"}); err != nil {
		t.Fatal(err)
	}
	if err := c.RefreshProjectViewPane("custom.pane"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetFileIconOverrides(FileIconOverridesRequest{
		Namespace: "custom.icons",
		Icons: map[string]FileIconSVG{
			"mapper": {SVG: `<svg viewBox="0 0 16 16"/>`},
		},
		PathIcons: map[string]string{
			"src/main/java/UserMapper.java": "mapper",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterVCSBranchMenuCommand(RegisterVCSBranchMenuCommandRequest{
		ID: "vcs.custom", Title: "Deploy Branch", OnlyLocal: true,
	}, func(ev VCSBranchMenuInvokeEvent) (VCSBranchMenuInvokeResult, error) {
		return VCSBranchMenuInvokeResult{OK: true, Message: ev.BranchName}, nil
	}); err != nil {
		t.Fatal(err)
	}
	branches, err := c.ListVCSBranches()
	if err != nil || len(branches.Branches) != 1 || branches.Branches[0].Name != "main" {
		t.Fatalf("ListVCSBranches = %+v, %v", branches, err)
	}
	if _, err := c.SubscribeRunLifecycle(SubscribeRunLifecycleRequest{}, func(ev RunLifecycleEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SubscribeRunOutput(RunOutputSubscribeRequest{}, func(ev RunOutputEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterBuildHook(RegisterBuildHookRequest{ID: "sdk.hook", Name: "SDK", Phase: "pre_build"},
		func(ev BuildHookEvent) (BuildHookResult, error) { return BuildHookResult{SDKPath: "/opt/sdk"}, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterRenameProvider(RegisterRenameProviderRequest{ID: "ren", Languages: []string{"odin"}},
		func(req RenameProviderRequest) (RenameProviderResponse, error) {
			return RenameProviderResponse{Handled: true}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterCompletionResolveProvider(RegisterCompletionResolveProviderRequest{ID: "comp", Languages: []string{"odin"}},
		func(req CompletionResolveRequest) (CompletionResolveResponse, error) {
			return CompletionResolveResponse{Handled: true, Detail: "ok"}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterHoverProvider(RegisterHoverProviderRequest{ID: "hov", Languages: []string{"xml"}},
		func(req HoverProviderRequest) (HoverProviderResponse, error) {
			return HoverProviderResponse{Handled: true, Markdown: "**hover**"}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterFormattingProvider(RegisterFormattingProviderRequest{ID: "fmt", Languages: []string{"xml"}},
		func(req FormattingProviderRequest) (FormattingProviderResponse, error) {
			return FormattingProviderResponse{Handled: true}, nil
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetTimer(SetTimerRequest{ID: "t1", DelayMs: 50}, func(ev TimerTickEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelTimer("t1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ShowModalDialog(ShowModalDialogRequest{ID: "d1", Title: "Confirm"}, func(res ModalDialogResult) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RegisterSettingsForm(RegisterSettingsPageRequest{
		ID: "ext", Title: "Extended",
		Fields: []SettingsField{
			{Key: "secret", Type: FieldPassword, Label: "Token"},
			{Key: "cfg", Type: FieldFilePath, Label: "Config"},
			{Key: "accent", Type: FieldColor, Label: "Color"},
			{Key: "size", Type: FieldSlider, Label: "Size", Min: 1, Max: 10, Step: 1},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(fc.calls) != 17 {
		t.Fatalf("expected 17 host calls, got %d: %v", len(fc.calls), fc.calls)
	}
}

func TestRunOutputSubscriptionClientAndJSON(t *testing.T) {
	rc := &recordingCaller{}
	client := NewClient(rc)

	var received []RunOutputEvent
	h, err := client.SubscribeRunOutput(RunOutputSubscribeRequest{
		ConfigTypes: []string{"spring_boot", "maven"},
		Streams:     []string{RunOutputStreamStdout, RunOutputStreamStderr},
	}, func(ev RunOutputEvent) error {
		received = append(received, ev)
		return nil
	})
	if err != nil || h == 0 {
		t.Fatalf("SubscribeRunOutput = h=%d, err=%v", h, err)
	}

	call := rc.calls[0]
	if call.service != ServiceTasks || call.method != MethodTasksSubscribeRunOutput || call.cb == nil {
		t.Fatalf("unexpected subscribeRunOutput call: %+v", call)
	}
	var decodedReq RunOutputSubscribeRequest
	if err := json.Unmarshal(call.payload, &decodedReq); err != nil {
		t.Fatalf("decode subscribeRunOutput request: %v", err)
	}
	if len(decodedReq.ConfigTypes) != 2 || len(decodedReq.Streams) != 2 || decodedReq.Streams[0] != RunOutputStreamStdout {
		t.Fatalf("unexpected decodedReq: %+v", decodedReq)
	}

	evIn, _ := json.Marshal(RunOutputEvent{
		SessionID:   "run-42",
		ConfigName:  "DemoApplication",
		Stream:      RunOutputStreamStdout,
		Text:        "==>  Preparing: SELECT id, name FROM t_user WHERE id = ?\n",
		TimestampMS: 1766302000123,
	})
	if _, err := call.cb(evIn); err != nil {
		t.Fatalf("run output callback: %v", err)
	}
	if len(received) != 1 || received[0].SessionID != "run-42" || received[0].ConfigName != "DemoApplication" ||
		received[0].Stream != RunOutputStreamStdout || received[0].TimestampMS != 1766302000123 ||
		!strings.Contains(received[0].Text, "Preparing:") {
		t.Fatalf("unexpected received run output events: %+v", received)
	}

	// Nil callback passes through as nil.
	h2, err := client.SubscribeRunOutput(RunOutputSubscribeRequest{}, nil)
	if err != nil || h2 == 0 {
		t.Fatalf("SubscribeRunOutput nil cb = h=%d, err=%v", h2, err)
	}
	if rc.calls[1].cb != nil {
		t.Fatal("expected nil callback when onEvent is nil")
	}

	// omitempty compactness check.
	minReqRaw, err := json.Marshal(RunOutputSubscribeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if string(minReqRaw) != `{}` {
		t.Fatalf("unexpected minimal RunOutputSubscribeRequest JSON: %s", minReqRaw)
	}
	minEvRaw, err := json.Marshal(RunOutputEvent{
		SessionID: "run-1",
		Stream:    RunOutputStreamStderr,
		Text:      "warn",
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(minEvRaw) != `{"session_id":"run-1","stream":"stderr","text":"warn"}` {
		t.Fatalf("unexpected minimal RunOutputEvent JSON: %s", minEvRaw)
	}
}

func TestHoverAndFormattingProvidersClientAndJSON(t *testing.T) {
	rc := &recordingCaller{}
	client := NewClient(rc)

	// 1. Hover Provider
	hovH, err := client.RegisterHoverProvider(RegisterHoverProviderRequest{
		ID:        "mybatisx.hover",
		Languages: []string{"java", "kotlin", "xml"},
		Priority:  20,
	}, func(req HoverProviderRequest) (HoverProviderResponse, error) {
		return HoverProviderResponse{
			Handled:  true,
			Markdown: "```sql\nSELECT * FROM t_user WHERE id = #{id}\n```",
			Range: &EditorRange{
				Start: EditorPosition{Line: req.Line, Column: 10},
				End:   EditorPosition{Line: req.Line, Column: 18},
			},
		}, nil
	})
	if err != nil || hovH == 0 {
		t.Fatalf("RegisterHoverProvider = h=%d, err=%v", hovH, err)
	}
	hovCall := rc.calls[0]
	if hovCall.service != ServiceLanguages || hovCall.method != MethodLanguagesRegisterHoverProvider || hovCall.cb == nil {
		t.Fatalf("unexpected hover call: %+v", hovCall)
	}
	var decodedHovReg RegisterHoverProviderRequest
	if err := json.Unmarshal(hovCall.payload, &decodedHovReg); err != nil {
		t.Fatalf("decode hover registration: %v", err)
	}
	if decodedHovReg.ID != "mybatisx.hover" || len(decodedHovReg.Languages) != 3 || decodedHovReg.Priority != 20 {
		t.Fatalf("unexpected decodedHovReg: %+v", decodedHovReg)
	}

	hovIn, _ := json.Marshal(HoverProviderRequest{
		Path:       "src/main/java/UserMapper.java",
		LanguageID: "java",
		Version:    4,
		Line:       12,
		Column:     14,
		Text:       "User findById(Long id);",
	})
	hovOut, err := hovCall.cb(hovIn)
	if err != nil {
		t.Fatalf("hover callback: %v", err)
	}
	var hovResp HoverProviderResponse
	if err := json.Unmarshal(hovOut, &hovResp); err != nil {
		t.Fatalf("decode HoverProviderResponse: %v", err)
	}
	if !hovResp.Handled || !strings.Contains(hovResp.Markdown, "SELECT * FROM t_user") ||
		hovResp.Range == nil || hovResp.Range.Start.Line != 12 || hovResp.Range.End.Column != 18 {
		t.Fatalf("unexpected HoverProviderResponse: %+v", hovResp)
	}

	// 2. Formatting Provider (range formatting + full document formatting)
	fmtH, err := client.RegisterFormattingProvider(RegisterFormattingProviderRequest{
		ID:        "mybatisx.sqlFormat",
		Languages: []string{"xml"},
		Priority:  15,
	}, func(req FormattingProviderRequest) (FormattingProviderResponse, error) {
		if req.Range == nil {
			return FormattingProviderResponse{Handled: false}, nil
		}
		return FormattingProviderResponse{
			Handled: true,
			Edits: []LanguageTextEdit{
				{
					StartLine:   req.Range.Start.Line,
					StartColumn: req.Range.Start.Column,
					EndLine:     req.Range.End.Line,
					EndColumn:   req.Range.End.Column,
					NewText:     "SELECT id\nFROM t_user\n<where>\n  <if test=\"id != null\">AND id = #{id}</if>\n</where>",
				},
			},
		}, nil
	})
	if err != nil || fmtH == 0 {
		t.Fatalf("RegisterFormattingProvider = h=%d, err=%v", fmtH, err)
	}
	fmtCall := rc.calls[1]
	if fmtCall.service != ServiceLanguages || fmtCall.method != MethodLanguagesRegisterFormattingProvider || fmtCall.cb == nil {
		t.Fatalf("unexpected formatting call: %+v", fmtCall)
	}

	fmtRangeIn, _ := json.Marshal(FormattingProviderRequest{
		Path:       "src/main/resources/mapper/UserMapper.xml",
		LanguageID: "xml",
		Version:    9,
		Text:       "<select id=\"findById\">select id from t_user <where><if test=\"id != null\">and id = #{id}</if></where></select>",
		Range: &EditorRange{
			Start: EditorPosition{Line: 4, Column: 4},
			End:   EditorPosition{Line: 4, Column: 96},
		},
		TabSize:      2,
		InsertSpaces: true,
	})
	fmtOut, err := fmtCall.cb(fmtRangeIn)
	if err != nil {
		t.Fatalf("formatting callback (range): %v", err)
	}
	var fmtResp FormattingProviderResponse
	if err := json.Unmarshal(fmtOut, &fmtResp); err != nil {
		t.Fatalf("decode FormattingProviderResponse: %v", err)
	}
	if !fmtResp.Handled || len(fmtResp.Edits) != 1 || !strings.Contains(fmtResp.Edits[0].NewText, "<where>") {
		t.Fatalf("unexpected FormattingProviderResponse: %+v", fmtResp)
	}

	// Whole-document request with Range omitted.
	fmtFullIn, _ := json.Marshal(FormattingProviderRequest{
		Path:       "src/main/resources/mapper/UserMapper.xml",
		LanguageID: "xml",
		Text:       "<mapper/>",
	})
	fmtFullOut, err := fmtCall.cb(fmtFullIn)
	if err != nil {
		t.Fatalf("formatting callback (full): %v", err)
	}
	if string(fmtFullOut) != `{"handled":false}` {
		t.Fatalf("expected compact unhandled FormattingProviderResponse JSON, got %s", fmtFullOut)
	}

	// Nil callbacks pass through cleanly.
	if _, err := client.RegisterHoverProvider(RegisterHoverProviderRequest{ID: "h.nil", Languages: []string{"xml"}}, nil); err != nil {
		t.Fatal(err)
	}
	if rc.calls[2].cb != nil {
		t.Fatal("expected nil callback for RegisterHoverProvider")
	}
	if _, err := client.RegisterFormattingProvider(RegisterFormattingProviderRequest{ID: "f.nil", Languages: []string{"xml"}}, nil); err != nil {
		t.Fatal(err)
	}
	if rc.calls[3].cb != nil {
		t.Fatal("expected nil callback for RegisterFormattingProvider")
	}

	// omitempty checks on minimal structs.
	minHovRespRaw, err := json.Marshal(HoverProviderResponse{Handled: false})
	if err != nil {
		t.Fatal(err)
	}
	if string(minHovRespRaw) != `{"handled":false}` {
		t.Fatalf("unexpected minimal HoverProviderResponse JSON: %s", minHovRespRaw)
	}
	minFmtReqRaw, err := json.Marshal(FormattingProviderRequest{
		Path:       "a.xml",
		LanguageID: "xml",
		Text:       "select 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(minFmtReqRaw) != `{"path":"a.xml","language_id":"xml","text":"select 1"}` {
		t.Fatalf("unexpected minimal FormattingProviderRequest JSON: %s", minFmtReqRaw)
	}
}

func TestProjectViewFileIconOverridesClientAndJSON(t *testing.T) {
	rc := &recordingCaller{}
	client := NewClient(rc)

	h, err := client.SetFileIconOverrides(FileIconOverridesRequest{
		Namespace: "mybatisx.icons",
		Icons: map[string]FileIconSVG{
			"mapper_java": {
				SVG:     `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="#C62828"/></svg>`,
				SVGDark: `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="#EF5350"/></svg>`,
			},
			"mapper_xml": {
				SVG: `<svg viewBox="0 0 16 16"><rect width="12" height="12" x="2" y="2"/></svg>`,
			},
		},
		PathIcons: map[string]string{
			"src/main/java/demo/UserMapper.java":       "mapper_java",
			"src/main/resources/mapper/UserMapper.xml": "mapper_xml",
		},
	})
	if err != nil || h == 0 {
		t.Fatalf("SetFileIconOverrides = h=%d, err=%v", h, err)
	}

	call := rc.calls[0]
	if call.service != ServiceProjectView || call.method != MethodProjectViewSetFileIconOverrides || call.cb != nil {
		t.Fatalf("unexpected setFileIconOverrides call: %+v", call)
	}
	var decoded FileIconOverridesRequest
	if err := json.Unmarshal(call.payload, &decoded); err != nil {
		t.Fatalf("decode FileIconOverridesRequest: %v", err)
	}
	if decoded.Namespace != "mybatisx.icons" || len(decoded.Icons) != 2 ||
		decoded.Icons["mapper_java"].SVGDark == "" || decoded.Icons["mapper_xml"].SVGDark != "" ||
		decoded.PathIcons["src/main/java/demo/UserMapper.java"] != "mapper_java" {
		t.Fatalf("unexpected decoded FileIconOverridesRequest: %+v", decoded)
	}

	// Idempotent clear (empty Icons and PathIcons omitted in JSON).
	h2, err := client.SetFileIconOverrides(FileIconOverridesRequest{Namespace: "mybatisx.icons"})
	if err != nil || h2 == 0 {
		t.Fatalf("SetFileIconOverrides clear = h=%d, err=%v", h2, err)
	}
	if string(rc.calls[1].payload) != `{"namespace":"mybatisx.icons"}` {
		t.Fatalf("unexpected clear FileIconOverridesRequest JSON: %s", rc.calls[1].payload)
	}

	// FileIconSVG omitempty check.
	minSVGRaw, err := json.Marshal(FileIconSVG{SVG: `<svg/>`})
	if err != nil {
		t.Fatal(err)
	}
	var minSVGMap map[string]any
	if err := json.Unmarshal(minSVGRaw, &minSVGMap); err != nil {
		t.Fatal(err)
	}
	if len(minSVGMap) != 1 || minSVGMap["svg"] != `<svg/>` {
		t.Fatalf("unexpected minimal FileIconSVG JSON: %s", minSVGRaw)
	}
}

func TestPhase2ClientErrorsAndCallbackPropagation(t *testing.T) {
	// Nil client / nil caller errors
	var nilClient *Client
	if _, err := nilClient.SubscribeRunOutput(RunOutputSubscribeRequest{}, nil); err == nil {
		t.Fatal("expected error from nil client on SubscribeRunOutput")
	}
	emptyClient := NewClient(nil)
	if _, err := emptyClient.RegisterHoverProvider(RegisterHoverProviderRequest{ID: "h", Languages: []string{"xml"}}, nil); err == nil {
		t.Fatal("expected error from nil caller on RegisterHoverProvider")
	}
	if _, err := emptyClient.RegisterFormattingProvider(RegisterFormattingProviderRequest{ID: "f", Languages: []string{"xml"}}, nil); err == nil {
		t.Fatal("expected error from nil caller on RegisterFormattingProvider")
	}
	if _, err := emptyClient.SetFileIconOverrides(FileIconOverridesRequest{Namespace: "ns"}); err == nil {
		t.Fatal("expected error from nil caller on SetFileIconOverrides")
	}

	// Host error propagation
	hostErr := errors.New("host denied")
	rcErr := &recordingCaller{
		errMap: map[string]error{
			ServiceTasks + "." + MethodTasksSubscribeRunOutput:                 hostErr,
			ServiceLanguages + "." + MethodLanguagesRegisterHoverProvider:      hostErr,
			ServiceLanguages + "." + MethodLanguagesRegisterFormattingProvider: hostErr,
			ServiceProjectView + "." + MethodProjectViewSetFileIconOverrides:   hostErr,
		},
	}
	errClient := NewClient(rcErr)
	if _, err := errClient.SubscribeRunOutput(RunOutputSubscribeRequest{}, nil); !errors.Is(err, hostErr) {
		t.Fatalf("expected host error from SubscribeRunOutput, got %v", err)
	}
	if _, err := errClient.RegisterHoverProvider(RegisterHoverProviderRequest{ID: "h", Languages: []string{"xml"}}, nil); !errors.Is(err, hostErr) {
		t.Fatalf("expected host error from RegisterHoverProvider, got %v", err)
	}
	if _, err := errClient.RegisterFormattingProvider(RegisterFormattingProviderRequest{ID: "f", Languages: []string{"xml"}}, nil); !errors.Is(err, hostErr) {
		t.Fatalf("expected host error from RegisterFormattingProvider, got %v", err)
	}
	if _, err := errClient.SetFileIconOverrides(FileIconOverridesRequest{Namespace: "ns"}); !errors.Is(err, hostErr) {
		t.Fatalf("expected host error from SetFileIconOverrides, got %v", err)
	}

	// Callback JSON decode errors & handler error propagation
	cbErr := errors.New("phase2 callback failed")
	rc := &recordingCaller{}
	c := NewClient(rc)

	if _, err := c.SubscribeRunOutput(RunOutputSubscribeRequest{}, func(RunOutputEvent) error {
		return cbErr
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[0].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in run output callback")
	}
	if _, err := rc.calls[0].cb([]byte(`{"session_id":"s1","stream":"stdout","text":"hi"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected run output callback error propagation, got %v", err)
	}

	if _, err := c.RegisterHoverProvider(RegisterHoverProviderRequest{ID: "h", Languages: []string{"xml"}},
		func(HoverProviderRequest) (HoverProviderResponse, error) {
			return HoverProviderResponse{}, cbErr
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[1].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in hover callback")
	}
	if _, err := rc.calls[1].cb([]byte(`{"path":"A.xml","language_id":"xml","line":1,"column":2,"text":"<a/>"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected hover callback error propagation, got %v", err)
	}

	if _, err := c.RegisterFormattingProvider(RegisterFormattingProviderRequest{ID: "f", Languages: []string{"xml"}},
		func(FormattingProviderRequest) (FormattingProviderResponse, error) {
			return FormattingProviderResponse{}, cbErr
		}); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.calls[2].cb([]byte("{bad-json")); err == nil {
		t.Fatal("expected JSON unmarshal error in formatting callback")
	}
	if _, err := rc.calls[2].cb([]byte(`{"path":"A.xml","language_id":"xml","text":"<a/>"}`)); !errors.Is(err, cbErr) {
		t.Fatalf("expected formatting callback error propagation, got %v", err)
	}
}
