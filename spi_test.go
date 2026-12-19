package agsloglogserverv1

import (
	"testing"

	"github.com/aif-go/ag-core/ag/ag_conf"
	"github.com/aif-go/ag-core/ag/ag_log/agslog"
)

type mapConfigReader struct {
	configs    *AgslogServerConfigs
	systemInfo *SystemInfo
}

func (m *mapConfigReader) Bind(i any, name ...string) error {
	if len(name) == 0 {
		return nil
	}
	switch name[0] {
	case AgSlogServerConfigKey:
		if dst, ok := i.(*AgslogServerConfigs); ok && m.configs != nil {
			*dst = *m.configs
		}
	case AgSlogServerConfigKey + ".systeminfo":
		if dst, ok := i.(*SystemInfo); ok && m.systemInfo != nil {
			*dst = *m.systemInfo
		}
	}
	return nil
}

func TestLogServerHandlerProviderWithoutGlobalBinder(t *testing.T) {
	// 确保全局 ag_conf.Binder 为 nil 时不会 panic
	origBinder := ag_conf.Binder
	ag_conf.Binder = nil
	defer func() {
		ag_conf.Binder = origBinder
	}()

	var provider agslog.LogHandlerProvider = NewLogServerHandlerProvider()
	if provider.Name() != "agslog_logserver_v1" {
		t.Fatalf("unexpected provider name: %s", provider.Name())
	}

	// 空配置应返回 nil, nil
	emptyHandlers, err := provider.BuildHandlers(&mapConfigReader{})
	if err != nil {
		t.Fatalf("BuildHandlers(empty) error: %v", err)
	}
	if len(emptyHandlers) != 0 {
		t.Fatalf("expected 0 handlers for empty config, got %d", len(emptyHandlers))
	}

	// 有效配置应成功构建 handler，且不依赖全局 ag_conf.Binder
	reader := &mapConfigReader{
		configs: &AgslogServerConfigs{
			Logs: map[string]AgslogServerConfig{
				"logsvr1": {
					LogType: "log",
					EnvType: "dev",
					Host:    "127.0.0.1",
					Port:    8081,
					Attrs: map[string]string{
						"service": "demo",
					},
				},
			},
		},
		systemInfo: &SystemInfo{
			Bank:        "demo-bank",
			SysName:     "demo-sys",
			AppName:     "demo-app",
			Compress:    true,
			AllowLevel:  "info",
			ClusterName: "cluster-a",
		},
	}

	handlers, err := provider.BuildHandlers(reader)
	if err != nil {
		t.Fatalf("BuildHandlers error: %v", err)
	}
	if len(handlers) != 1 {
		t.Fatalf("expected 1 handler, got %d", len(handlers))
	}
	if handlers[0] == nil {
		t.Fatalf("expected non-nil handler")
	}

	// 验证 StagedModule 结构完整
	mod := FxAgLogServerStagedModule()
	if mod.Name != "agslog_logserver_v1" || len(mod.Bootstrap) == 0 {
		t.Fatalf("unexpected StagedModule: %+v", mod)
	}
}
