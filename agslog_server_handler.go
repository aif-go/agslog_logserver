package agsloglogserverv1

import (
	// "ag-core/contribute/agslog_logserver_v1/config"

	"ag-core/ag/ag_log/agslog"
	"context"
	"fmt"
	"log/slog"

	slogmulti "github.com/samber/slog-multi"
)

type (
	AgslogHandlerBuilder struct {
		Conf *AgslogServerConfigs
		// GrpcClient datacollect.Client

	}

	AgslogHandler struct {
		Name    string
		Handler slog.Handler
	}
)

func (b *AgslogHandlerBuilder) BuildAgslogServerHandlers() []slog.Handler {
	conf := b.Conf
	if conf == nil {
		return nil
	}

	handlers := []slog.Handler{}

	confs := conf.Logs

	for hname, conf := range confs {
		handler := b.buildHandlerWithConfig(hname, &conf)
		handlers = append(handlers, handler)
	}

	return handlers
}

func (b *AgslogHandlerBuilder) buildHandlerWithConfig(hname string, conf *AgslogServerConfig) slog.Handler {
	// key := clikey(conf)
	// TODO 缓存client

	cli, err := NewLogServerKitexClient(conf)
	if err != nil {
		slog.Error("NewLogServerKitexClient failed", "err", err)
		return nil
	}

	handler := slogmulti.NewHandleInlineHandler(func(ctx context.Context, groups []string, attrs []slog.Attr, record slog.Record) error {
		// 转换日志请求

		logm := slogRecordToProtoBufLog(ctx, groups, attrs, record)

		// 调用日志服务
		_, err := cli.Send(ctx, logm)
		if err != nil {
			return err
		}

		return nil
	})

	nameHandler := agslog.WrapNamedHandlerIfNeed(hname, handler)

	return nameHandler

}

func clikey(conf *AgslogServerConfig) string {
	key := fmt.Sprintf("%s:%s", conf.Host, conf.Port)
	return key
}
