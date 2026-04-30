package test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	agsloglogserverv1 "gitlab.allinfinance.com/aifgo/agslog_logserver_v1"

	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_common/agmetadata"
	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_conf"
	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_log"
	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_log/agslog"
	"gitlab.allinfinance.com/aifgo/ag-core/fxs"

	_ "net/http/pprof"

	"go.uber.org/fx"
)

func TestLogServerV1Handler(t *testing.T) {
	defer func() {
		time.Sleep(time.Second * 2)
	}()

	// 启动 http pprof
	go func() {
		http.ListenAndServe(":6061", nil)
	}()

	os.Setenv(ag_conf.AppConfKey, "logserver_v1_handler_test.yaml")

	fxapp := fx.New(
		// 加载配置
		fxs.FxAgConfModule,

		/* aglog */
		// // agslog
		// agslog.FxAgSlogProvide,
		// // fanout
		// fanout.FxAgSlogFanoutProvide,
		// // async
		// async.FxAglogAsyncProvide,
		// slogzap.FxAgSlogZapProvide,

		ag_log.FxAglogMode,

		agsloglogserverv1.FxAgLogServerV1Provide,
	)

	fxapp.Start(context.Background())

	logger := agslog.GetSlogByName("logsvr1")

	ctx := context.Background()
	ctx = agmetadata.AppendMdToContext(ctx, agmetadata.MD{
		"traceId": "1234563fd",
	})

	agsloglogserverv1.SetExtractTraceIdFunc(func(ctx context.Context) string {
		traceId, ok := agmetadata.GetValueFromContext(ctx, "traceId")
		if ok {
			return traceId
		}
		return "NONE"
	})

	logger.InfoContext(ctx, "ctx_logi: test")

	// _test_log(logger, "test")

	// for i := 0; i < 100; i++ {
	// 	time.Sleep(time.Second * 3)
	// 	_test_log(logger, fmt.Sprintf("test %d", i))
	// }
}

func _test_log(logger *slog.Logger, msg string) {
	logger.Info(fmt.Sprintf("logi: %s", msg), "k1", "v1")
	// logger.Debug(fmt.Sprintf("logd: %s", msg), "k2", "v2")
	// logger.Warn(fmt.Sprintf("logw: %s", msg), "k3", "v3")
	// logger.Error(fmt.Sprintf("loge: %s", msg), "k4", "v4")
}
