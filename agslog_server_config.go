package agsloglogserverv1

const (
	AgSlogServerConfigKey = "agslog.server.v1"
)

type (
	AgslogServerConfigs struct {
		Logs map[string]AgslogServerConfig
	}

	AgslogServerConfig struct {
		Host string
		Port int

		LogType string

		Attrs map[string]string
	}
)
