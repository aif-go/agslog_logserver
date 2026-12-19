package agsloglogserverv1

const (
	AgSlogServerConfigKey = "aglog.logserver.v1"
)

type (
	AgslogServerConfigs struct {
		Logs map[string]AgslogServerConfig
	}

	AgslogServerConfig struct {
		LogType string
		EnvType string

		Host string
		Port int

		GRPCConnPoolSize uint32

		Attrs map[string]string

		Pattern string
	}

	ConfOptions struct {
		LogType string
		EnvType string

		Pattern          string
		ContentFormatter *contentFormatter
		SystemInfo       *SystemInfo
	}
)

func initConfOptions(conf *AgslogServerConfig) *ConfOptions {

	opt := &ConfOptions{
		LogType: "log",
		EnvType: "dev",
	}

	if conf.LogType != "" {
		opt.LogType = conf.LogType
	}
	if conf.EnvType != "" {
		opt.EnvType = conf.EnvType
	}

	pattern := conf.Pattern
	if pattern != "" {
		opt.Pattern = pattern
		opt.ContentFormatter = getFormatter(pattern)
	}

	return opt
}
