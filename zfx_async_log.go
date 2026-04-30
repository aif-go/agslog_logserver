package agsloglogserverv1

import (
	"log/slog"

	"go.uber.org/fx"
)

// FxAglogServerV1Provide 日志服务器提供器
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


