package agsloglogserverv1

import (
	"github.com/aif-go/ag-core/ag/ag_conf"
	"github.com/aif-go/ag-core/ag/ag_log/agslog"
)

// BindAgLogServerConfigsWithReader 使用最小 ConfigReader 接口绑定日志服务器配置。
func BindAgLogServerConfigsWithReader(r agslog.ConfigReader) (*AgslogServerConfigs, error) {
	conf := &AgslogServerConfigs{}
	if err := r.Bind(conf, AgSlogServerConfigKey); err != nil {
		return nil, err
	}
	return conf, nil
}

// BindAgLogServerConfigs 绑定日志服务器配置（保留向后兼容）。
func BindAgLogServerConfigs(binder ag_conf.IBinder) (*AgslogServerConfigs, error) {
	return BindAgLogServerConfigsWithReader(binder)
}
