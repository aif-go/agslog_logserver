package test

import (
	"fmt"
	"log/slog"
	"os"
	"testing"

	slogformatter "github.com/samber/slog-formatter"
)

func TestFormatter(t *testing.T) {
	formats := []slogformatter.Formatter{}

	// Format
	format1 := slogformatter.Format(func(keys []string, level string, value slog.Value) slog.Value {
		fmt.Printf("keys: %v, level: %v, value: %v\n", keys, level, value)
		return value
	})
	formats = append(formats, format1)

	// FormatByKey
	format2 := slogformatter.FormatByKey("app", func(value slog.Value) slog.Value {
		return slog.StringValue(fmt.Sprintf("===%s===", value.String()))
	})
	formats = append(formats, format2)

	//
	// slogformatter.Format

	handler := slogformatter.NewFormatterHandler(formats...)(
		slog.NewTextHandler(os.Stdout, nil),
	)

	handler.WithAttrs([]slog.Attr{
		slog.String("name", "sirius"),
	})

	logger := slog.New(handler)
	logger.Info("test", "app", "test")

}
