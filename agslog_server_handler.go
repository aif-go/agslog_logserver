package agsloglogserverv1

import (
	// "gitlab.allinfinance.com/aifgo/agslog_logserver_v1/config"

	"context"
	"fmt"
	"log/slog"

	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_log/agslog"

	slogmulti "github.com/samber/slog-multi"
)

type (
	AgslogHandlerBuilder struct {
		Conf *AgslogServerConfigs
	}
)

func NewAgslogHandlerBuilder(conf *AgslogServerConfigs) *AgslogHandlerBuilder {
	return &AgslogHandlerBuilder{
		Conf: conf,
	}
}

func (b *AgslogHandlerBuilder) BuildAgslogServerHandlers() []slog.Handler {
	conf := b.Conf
	if conf == nil {
		return nil
	}

	handlers := []slog.Handler{}

	confs := conf.Logs

	for hname, conf := range confs {
		handler := b.buildHandlerWithConfig(hname, &conf)
		if handler != nil {
			handlers = append(handlers, handler)
		}
	}

	return handlers
}

func (b *AgslogHandlerBuilder) buildHandlerWithConfig(hname string, conf *AgslogServerConfig) slog.Handler {
	// key := clikey(conf)
	// TODO 缓存client

	cli, err := GetOrCreateLogServerKitexClient(conf)
	if err != nil {
		// slog.Error("GetOrCreateLogServerKitClient failed", "err", err)
		fmt.Printf("[ERROR] GetOrCreateLogServerKitClient failed, err: %v\n", err)
		return nil
	}

	opt := initConfOptions(conf)
	allowLevelKey := GetSystemInfo().AllowLevel
	allowLevel, ok := LevelMap[allowLevelKey]
	if !ok {
		fmt.Printf("[ERROR] AllowLevel not found, key: %s\n", allowLevelKey)
		allowLevel = slog.LevelDebug
	}

	handler := slogmulti.NewHandleInlineHandler(func(ctx context.Context, groups []string, attrs []slog.Attr, record slog.Record) error {
		// 日志级别小于允许级别，直接返回
		if !checkLogLevel(allowLevel, record) {
			return nil
		}

		// 转换日志请求
		logm, err := slogRecordToProtoBufLog(ctx, groups, attrs, record, opt)
		if err != nil {
			return err
		}

		// 调用日志服务
		_, err = cli.Send(ctx, logm)

		if err != nil {
			return err
		}

		return nil
	})

	attrs := conf.Attrs
	logAttrs := []slog.Attr{}

	for k, v := range attrs {
		logAttrs = append(logAttrs, slog.String(k, v))
	}

	handler = handler.WithAttrs(logAttrs)

	nameHandler := agslog.WrapNamedHandlerIfNeed(hname, handler)

	return nameHandler

}

func checkLogLevel(allowLevel slog.Level, record slog.Record) bool {
	return record.Level >= allowLevel
}
