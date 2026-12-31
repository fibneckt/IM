package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	SocialRpc zrpc.RpcClientConf
	zrpc.RpcServerConf

	Mongo struct {
		Url string
		Db  string
	}
}
