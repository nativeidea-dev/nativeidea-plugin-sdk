package pluginapi

import (
	"encoding/json"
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

	if len(fc.calls) != 13 {
		t.Fatalf("expected 13 host calls, got %d: %v", len(fc.calls), fc.calls)
	}
}
