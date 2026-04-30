package agsloglogserverv1

import (
	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_conf"
	"fmt"
	"log/slog"
	"sync"
)

var (
	systemInfo *SystemInfo
	sinfoMutex sync.RWMutex

	LevelMap = map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
	}
)

type (
	SystemInfo struct {
		Bank        string
		SysName     string
		AppName     string
		Compress    bool
		AllowLevel  string
		ClusterName string
		// ContentPattern string
	}
)

func GetSystemInfo() *SystemInfo {
	if systemInfo == nil {
		sinfoMutex.Lock()
		defer sinfoMutex.Unlock()

		if systemInfo != nil {
			return systemInfo
		}

		sinfo := defaultSystemInfo()
		err := ag_conf.Binder.Bind(sinfo, fmt.Sprintf("%s.systeminfo", AgSlogServerConfigKey))
		if err != nil {
			slog.Error("Bind system info failed", "err", err)
			return &SystemInfo{}
		}
		systemInfo = sinfo
	}
	return systemInfo
}

func defaultSystemInfo() *SystemInfo {
	return &SystemInfo{
		Bank:        "unknown",
		SysName:     "unknown",
		AppName:     "unknown",
		Compress:    true,
		AllowLevel:  "debug",
		ClusterName: "cluster1",
		// ContentPattern: "",
	}
}
