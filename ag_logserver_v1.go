package agsloglogserverv1

import (
	"gitlab.allinfinance.com/aifgo/ag-core/ag/ag_conf"
)

// BindAsyncConfig 绑定异步配置
func BindAgLogServerConfigs(binder ag_conf.IBinder) (*AgslogServerConfigs, error) {
	conf := &AgslogServerConfigs{}
	err := binder.Bind(conf, AgSlogServerConfigKey)
	if err != nil {
		return nil, err
	}
	return conf, nil
}
