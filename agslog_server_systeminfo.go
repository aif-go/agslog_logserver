package agsloglogserverv1

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/aif-go/ag-core/ag/ag_conf"
	"github.com/aif-go/ag-core/ag/ag_log/agslog"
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

// BindSystemInfo 使用最小 ConfigReader 接口绑定系统信息，不依赖全局 ag_conf.Binder。
func BindSystemInfo(r agslog.ConfigReader) (*SystemInfo, error) {
	sinfo := defaultSystemInfo()
	if r == nil {
		return sinfo, nil
	}
	if err := r.Bind(sinfo, fmt.Sprintf("%s.systeminfo", AgSlogServerConfigKey)); err != nil {
		return nil, err
	}
	return sinfo, nil
}

func GetSystemInfo() *SystemInfo {
	if systemInfo == nil {
		sinfoMutex.Lock()
		defer sinfoMutex.Unlock()

		if systemInfo != nil {
			return systemInfo
		}

		if ag_conf.Binder == nil {
			return defaultSystemInfo()
		}

		sinfo, err := BindSystemInfo(ag_conf.Binder)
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
