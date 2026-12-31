package svc

import (
	"IM/apps/im/immodels"
	"IM/apps/im/rpc/imclient"
	"IM/apps/im/ws/internal/config"
	"IM/apps/task/mq/mqclient"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Im     imclient.Im
	Config config.Config

	immodels.ChatLogModel
	mqclient.MsgChatTransferClient
	mqclient.MsgReadTransferClient
}

func NewServiceContext(config config.Config) *ServiceContext {
	return &ServiceContext{
		Im:                    imclient.NewIm(zrpc.MustNewClient(config.ImRpc)),
		Config:                config,
		MsgChatTransferClient: mqclient.NewMsgChatTransferClient(config.MsgChatTransfer.Addrs, config.MsgChatTransfer.Topic),
		MsgReadTransferClient: mqclient.NewMsgReadTransferClient(config.MsgReadTransfer.Addrs, config.MsgReadTransfer.Topic),
		ChatLogModel:          immodels.MustChatLogModel(config.Mongo.Url, config.Mongo.Db),
	}
}
