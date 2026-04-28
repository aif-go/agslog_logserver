package agsloglogserverv1

import (
	"ag-core/contribute/agslog_logserver_v1/api/log"
	"context"
	"log/slog"

	"google.golang.org/protobuf/proto"
)

func slogRecordToProtoBufLog(
	ctx context.Context, groups []string, attrs []slog.Attr, record slog.Record,
) *log.ProtoBufMessage {
	logm := &log.ProtoBufMessage{}

	logb := convertToProtoBufLog(ctx, groups, attrs, record)

	logAry := &log.ProtoBufLogArray{}
	logAry.Log = append(logAry.Log, logb)

	// proto序列化logAry
	logAryBytes, _ := proto.Marshal(logAry)

	// zip压缩
	logAryBytes = zipCompress(logAryBytes)

	return logm
}

func convertToProtoBufLog(
	ctx context.Context, groups []string, attrs []slog.Attr, record slog.Record,
) *log.ProtoBufLog {
	// TODO 转换slog.Record到log.ProtoBufLog
	logb := &log.ProtoBufLog{}

	// 设置traceId
	logb.TraceId = "" // TODO
	logb.Bank = ""    // TODO

	return logb
}

func zipCompress(data []byte) []byte {
	// TODO zip压缩data
	return data
}
