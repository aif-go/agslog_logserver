package agsloglogserverv1

import (
	"context"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultContentPattern = "{time} [{level}] {msg}"
	FormatKeyTime         = "time"
	FormatKeyLevel        = "level"
	FormatKeyMsg          = "msg"
	FormatKeyCaller       = "caller"
	FormatKeyTraceId      = "traceId"
	FormatKeyGroups       = "groups"
	FormatKeyAttrs        = "attrs"
)

var formatterCache sync.Map

type logPart struct {
	isKey bool
	val   string
}

type contentFormatter struct {
	parts []logPart
}

func getFormatter(pattern string) *contentFormatter {
	if pattern == "" {
		pattern = defaultContentPattern
	}
	if f, ok := formatterCache.Load(pattern); ok {
		return f.(*contentFormatter)
	}
	f := newContentFormatter(pattern)
	formatterCache.Store(pattern, f)
	return f
}

func newContentFormatter(pattern string) *contentFormatter {
	return &contentFormatter{parts: parsePattern(pattern)}
}

func (f *contentFormatter) format(
	ctx context.Context,
	attrs []slog.Attr,
	groups []string,
	record slog.Record,
	// attrMap map[string]string,
) string {
	attrMap := collectAttrs(record, attrs)

	b := new(strings.Builder)
	var callerCache callerInfo
	callerResolved := false

	for _, p := range f.parts {
		if !p.isKey {
			b.WriteString(p.val)
			continue
		}
		switch p.val {
		case FormatKeyTime:
			b.WriteString(layoutTime(record.Time))
		case FormatKeyLevel:
			b.WriteString(record.Level.String())
		case FormatKeyMsg:
			b.WriteString(record.Message)
		case FormatKeyCaller:
			if !callerResolved {
				callerCache = getCaller(record.PC)
				callerResolved = true
			}
			b.WriteString(callerCache.String())
		case FormatKeyTraceId:
			b.WriteString(extractTraceId(ctx))
		case FormatKeyGroups:
			b.WriteString(strings.Join(groups, "."))
		case FormatKeyAttrs:
			b.WriteString(formatAttrMap(attrMap))
		default:
			if v, ok := attrMap[p.val]; ok {
				b.WriteString(v)
			}
		}
	}
	return b.String()
}

func parsePattern(pattern string) []logPart {
	parts := make([]logPart, 0, 16)
	i := 0
	for i < len(pattern) {
		if pattern[i] == '{' {
			end := strings.IndexByte(pattern[i+1:], '}')
			if end == -1 {
				parts = append(parts, logPart{val: pattern[i:]})
				break
			}
			key := pattern[i+1 : i+1+end]
			parts = append(parts, logPart{isKey: true, val: key})
			i += end + 2
		} else {
			start := i
			for i < len(pattern) && pattern[i] != '{' {
				i++
			}
			parts = append(parts, logPart{val: pattern[start:i]})
		}
	}
	return parts
}

type callerInfo struct {
	file     string
	line     int
	funcName string
}

func (c callerInfo) String() string {
	if c.file == "" {
		return ""
	}
	shortFile := c.file
	if idx := strings.LastIndexByte(c.file, '/'); idx >= 0 {
		shortFile = c.file[idx+1:]
	}
	return c.funcName + "(" + shortFile + ":" + strconv.Itoa(c.line) + ")"
}

func getCaller(pc uintptr) callerInfo {
	if pc == 0 {
		return callerInfo{}
	}
	frame, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	return callerInfo{
		file:     frame.File,
		line:     frame.Line,
		funcName: frame.Function,
	}
}

func layoutTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05.000")
}

func formatAttrMap(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	b := new(strings.Builder)
	for k, v := range m {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
	}
	return b.String()
}

func collectAttrs(record slog.Record, handlerAttrs []slog.Attr) map[string]string {
	m := make(map[string]string)
	record.Attrs(func(a slog.Attr) bool {
		m[a.Key] = attrString(a)
		return true
	})
	for _, a := range handlerAttrs {
		m[a.Key] = attrString(a)
	}
	return m
}

func attrString(a slog.Attr) string {
	if a.Value.Kind() == slog.KindGroup {
		var b strings.Builder
		for _, ga := range a.Value.Group() {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(ga.Key)
			b.WriteByte('=')
			b.WriteString(attrString(ga))
		}
		return b.String()
	}
	return a.Value.String()
}
