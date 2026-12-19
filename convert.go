package agsloglogserverv1

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"sync/atomic"

	"github.com/aif-go/ag-core/ag/ag_log/agslog"
	"github.com/aif-go/agslog_logserver/api/log"

	"github.com/petermattis/goid"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
)

func slogRecordToProtoBufLog(
	ctx context.Context,
	groups []string,
	attrs []slog.Attr,
	record slog.Record,
	// conf *AgslogServerConfig,
	opt *ConfOptions,
) (*log.ProtoBufMessage, error) {

	systemInfo := opt.SystemInfo
	if systemInfo == nil {
		systemInfo = GetSystemInfo()
	}
	logtype := opt.LogType
	compress := systemInfo.Compress

	var msg []byte
	switch logtype {
	case "log":
		logb := convertToProtoBufLog(ctx, groups, attrs, record, opt)

		logAry := &log.ProtoBufLogArray{}
		logAry.Log = append(logAry.Log, logb)

		// proto序列化logAry
		logAryBytes, err := proto.Marshal(logAry)
		if err != nil {
			return nil, err
		}
		if compress {
			// zip压缩
			msg = zipCompress(logAryBytes)
		} else {
			msg = logAryBytes
		}
	case "gate_msg":
		gateMsg := convertToProtoBufGateMsg(ctx, groups, attrs, record, opt)

		msgAry := &log.ProtoBufGateMsgArray{}
		msgAry.GateMsg = append(msgAry.GateMsg, gateMsg)

		msgAryBytes, err := proto.Marshal(msgAry)
		if err != nil {
			return nil, err
		}
		if compress {
			// zip压缩
			msg = zipCompress(msgAryBytes)
		} else {
			msg = msgAryBytes
		}
	case "trace":
		return nil, nil // 暂无实现
	default:
		return nil, nil
	}

	// fmt.Printf("Hex: %x\n", msg)

	return &log.ProtoBufMessage{
		Type: opt.LogType,
		Msg:  msg,
	}, nil
}

// convertToProtoBufLog 转换slog.Record到log.ProtoBufLog
func convertToProtoBufLog(
	ctx context.Context,
	groups []string,
	attrs []slog.Attr,
	record slog.Record,
	// conf *AgslogServerConfig,
	opt *ConfOptions,
) *log.ProtoBufLog {

	sinfo := opt.SystemInfo
	if sinfo == nil {
		sinfo = GetSystemInfo()
	}
	envtype := opt.EnvType

	frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()

	// formatter := getFormatter(sinfo.ContentPattern)
	// attrMap := collectAttrs(record, attrs)
	// formattedMessage := formatter.format(ctx, groups, record, attrMap)
	formattedMessage := record.Message
	if opt.ContentFormatter != nil {
		formattedMessage = opt.ContentFormatter.format(ctx, attrs, groups, record)
	}

	logb := &log.ProtoBufLog{
		TraceId:    extractTraceId(ctx),
		ClassName:  loggerName(ctx),
		ThreadName: fmt.Sprintf("%d", goid.Get()), // 协程id
		// MethodName:     fmt.Sprintf("%s:%d:%s", frame.File, frame.Line, frame.Function),
		MethodName:     fmt.Sprintf("%s:%d", frame.Function, frame.Line),
		LogLevel:       record.Level.String(),
		Bank:           sinfo.Bank,
		SysName:        sinfo.SysName,
		AppName:        sinfo.AppName,
		CreateTimeLong: record.Time.UnixMilli(),
		Content:        formattedMessage,
		Env:            envtype,
		Tags:           make(map[string]string),
	}

	logb.Tags["clusterName"] = sinfo.ClusterName
	return logb
}

// convertToProtoBufGateMsg 转换slog.Record到log.ProtoBufGateMsg
func convertToProtoBufGateMsg(
	ctx context.Context,
	groups []string,
	attrs []slog.Attr,
	record slog.Record,
	opt *ConfOptions,
) *log.ProtoBufGateMsg {
	sinfo := opt.SystemInfo
	if sinfo == nil {
		sinfo = GetSystemInfo()
	}

	// formatter := getFormatter(sinfo.ContentPattern)
	// attrMap := collectAttrs(record, attrs)
	// formattedMessage := formatter.format(ctx, groups, record, attrMap)
	formattedMessage := record.Message
	if opt.ContentFormatter != nil {
		formattedMessage = opt.ContentFormatter.format(ctx, attrs, groups, record)
	}

	logb := &log.ProtoBufGateMsg{
		TraceId:        extractTraceId(ctx),
		Bank:           sinfo.Bank,
		SysName:        sinfo.SysName,
		AppName:        sinfo.AppName,
		CreateTimeLong: record.Time.UnixMilli(),
		Content:        formattedMessage,
		Env:            opt.EnvType,
		Tags:           make(map[string]string),
	}

	logb.Tags["clusterName"] = sinfo.ClusterName
	return logb
}

func zipCompress(data []byte) []byte {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := w.Write(data); err != nil {
		// slog.Error("zlib compress error", "err", err)
		return data // 压缩失败返回原始数据
	}
	w.Close()
	return b.Bytes()
}

func loggerName(ctx context.Context) string {
	startName := ctx.Value(agslog.HandlerStartCtxKey{})
	if startName == nil {
		return ""
	}
	return startName.(string)
}

/* extractTraceId */
var (
	// 定义函数类型，简化代码
	// extractFunc func(ctx context.Context) string

	// 原子存储函数指针
	extractTraceIdFuncPtr atomic.Value
)

func init() {
	// 初始化默认提取函数
	extractTraceIdFuncPtr.Store(otelExtractTraceId)
}

// extractTraceId 提取 traceId
func extractTraceId(ctx context.Context) string {
	// 类型断言 + 安全判断
	f, ok := extractTraceIdFuncPtr.Load().(func(ctx context.Context) string)
	if !ok || f == nil {
		return "N/A"
	}
	return f(ctx)
}

// otelExtractTraceId 默认实现：从 OpenTelemetry 提取
func otelExtractTraceId(ctx context.Context) string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.HasTraceID() {
		return spanCtx.TraceID().String()
	}
	return "N/A"
}

// SetExtractTraceIdFunc 动态设置自定义提取函数
func SetExtractTraceIdFunc(f func(ctx context.Context) string) {
	if f == nil {
		return
	}
	extractTraceIdFuncPtr.Store(f)
}
