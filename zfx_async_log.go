package agsloglogserverv1

import (
	"log/slog"

	"github.com/aif-go/ag-core/ag"
	"go.uber.org/fx"
)

// FxAgLogServerStagedModule 供 ag.Run() / Bootstrap Stage 6 使用。
func FxAgLogServerStagedModule() ag.StagedModule {
	return ag.StagedModule{
		Name: "agslog_logserver_v1",
		Bootstrap: []fx.Option{
			fx.Provide(ag.AsLogHandlerProvider(NewLogServerHandlerProvider)),
		},
	}
}

// FxAgLogServerV1Provide 日志服务器提供器（保留给传统单容器 fx 应用使用）
var FxAgLogServerV1Provide = fx.Provide(
	BindAgLogServerConfigs,
	NewAgslogHandlerBuilder,
	fx.Annotate(
		func(build *AgslogHandlerBuilder) []slog.Handler {
			return build.BuildAgslogServerHandlers()
		},
		fx.ResultTags(`group:"agslog.handlers"`),
	),
)


