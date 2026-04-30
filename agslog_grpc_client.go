package agsloglogserverv1

import (
	"gitlab.allinfinance.com/aifgo/agslog_logserver_v1/internal/adpgen/kitex/datacollect"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/transport"
)

var clientCache sync.Map

func GetOrCreateLogServerKitexClient(conf *AgslogServerConfig) (datacollect.Client, error) {

	key := clikey(conf)
	if cli, ok := clientCache.Load(key); ok {
		return cli.(datacollect.Client), nil
	}

	// 获取服务端点名配置：
	// demobEndpoint := "agdemoc_kitex"
	demobEndpoint := "logserver_v1"

	// 日志服务地址
	host := conf.Host
	port := conf.Port
	opts := []client.Option{}
	opts = append(opts,
		client.WithHostPorts(fmt.Sprintf("%s:%d", host, port)), // 直连
	)

	// 连接池配置
	// conpool := connpool.IdleConfig{
	// 	MinIdlePerAddress: 1,
	// 	MaxIdlePerAddress: 1,
	// 	MaxIdleGlobal:     1,
	// 	MaxIdleTimeout:    time.Minute,
	// }
	// opts = append(opts, client.WithLongConnection(conpool))

	// 传输协议
	client.WithTransportProtocol(transport.GRPC)

	// client.WithGRPCKeepaliveParams()
	grpcConnPoolSize := conf.GRPCConnPoolSize
	if grpcConnPoolSize <= 0 {
		grpcConnPoolSize = 1
	}
	opts = append(opts, client.WithGRPCConnPoolSize(grpcConnPoolSize))

	// 传输协议
	opts = append(opts, client.WithTransportProtocol(transport.GRPC))

	opts = append(opts, client.WithRPCTimeout(time.Second*5))

	// 创建客户端
	grpcCli, err := datacollect.NewClient(
		demobEndpoint,
		opts...,
	)

	actual, _ := clientCache.LoadOrStore(key, grpcCli)

	return actual.(datacollect.Client), err
}

func clikey(conf *AgslogServerConfig) string {
	key := fmt.Sprintf("%s:%d", conf.Host, conf.Port)
	return key
}
