package agsloglogserverv1

import (
	// "github.com/aif-go/agslog_logserver/config"

	"context"
	"fmt"
	"log/slog"

	"github.com/aif-go/ag-core/ag/ag_log/agslog"

	slogmulti "github.com/samber/slog-multi"
)

type (
	AgslogHandlerBuilder struct {
		Conf       *AgslogServerConfigs
		SystemInfo *SystemInfo
	}

	// LogServerHandlerProvider 实现 agslog.LogHandlerProvider SPI，支持 Bootstrap Stage 6 与按需配置绑定。
	LogServerHandlerProvider struct{}
)

func NewLogServerHandlerProvider() *LogServerHandlerProvider {
	return &LogServerHandlerProvider{}
}

func (p *LogServerHandlerProvider) Name() string {
	return "agslog_logserver_v1"
}

func (p *LogServerHandlerProvider) BuildHandlers(r agslog.ConfigReader) ([]slog.Handler, error) {
	conf, err := BindAgLogServerConfigsWithReader(r)
	if err != nil {
		return nil, err
	}
	if conf == nil || len(conf.Logs) == 0 {
		return nil, nil
	}

	sinfo, err := BindSystemInfo(r)
	if err != nil {
		return nil, err
	}

	builder := &AgslogHandlerBuilder{
		Conf:       conf,
		SystemInfo: sinfo,
	}
	return builder.BuildAgslogServerHandlers(), nil
}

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

	sinfo := b.SystemInfo
	if sinfo == nil {
		sinfo = GetSystemInfo()
	}

	opt := initConfOptions(conf)
	opt.SystemInfo = sinfo

	allowLevelKey := sinfo.AllowLevel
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
