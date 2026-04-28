package agsloglogserverv1

import (
	"ag-core/contribute/agslog_logserver_v1/internal/adpgen/kitex/datacollect"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/connpool"
	"github.com/cloudwego/kitex/transport"
)

// func NewGrpcClient() datacollect.Client {
// 	return datacollect.NewClient()
// }

func NewLogServerKitexClient(conf *AgslogServerConfig) (datacollect.Client, error) {
	// 获取服务端点名配置：
	// demobEndpoint := "agdemoc_kitex"
	demobEndpoint := "agslog_logserver_v1"

	// 日志服务地址
	host := conf.Host
	port := conf.Port
	opts := []client.Option{}
	opts = append(opts,
		client.WithHostPorts(fmt.Sprintf("%s:%d", host, port)), // 直连
	)

	// 连接池配置
	conpool := connpool.IdleConfig{
		MinIdlePerAddress: 1,
		MaxIdlePerAddress: 3,
		MaxIdleGlobal:     10,
		MaxIdleTimeout:    time.Minute,
	}
	opts = append(opts, client.WithLongConnection(conpool))

	// 传输协议
	opts = append(opts, client.WithTransportProtocol(transport.GRPC))

	// 创建客户端
	hellocli, err := datacollect.NewClient(
		demobEndpoint,
		opts...,
	)

	return hellocli, err
}
