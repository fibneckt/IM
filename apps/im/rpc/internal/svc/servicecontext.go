package svc

import (
	"IM/apps/im/immodels"
	"IM/apps/im/rpc/internal/config"
	"IM/apps/social/rpc/socialclient"
	"github.com/zeromicro/go-zero/zrpc"
)

// 设置模型上下文被上下文使用
type ServiceContext struct {
	Social socialclient.Social
	Config config.Config

	immodels.ChatLogModel
	immodels.ConversationsModel
	immodels.ConversationModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Social: socialclient.NewSocial(zrpc.MustNewClient(c.SocialRpc)),
		Config: c,

		ChatLogModel:       immodels.MustChatLogModel(c.Mongo.Url, c.Mongo.Db),
		ConversationModel:  immodels.MustConversationModel(c.Mongo.Url, c.Mongo.Db),
		ConversationsModel: immodels.MustConversationsModel(c.Mongo.Url, c.Mongo.Db),
	}
}
