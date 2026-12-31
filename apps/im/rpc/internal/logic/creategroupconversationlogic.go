package logic

import (
	"IM/apps/im/rpc/im"
	"IM/apps/im/rpc/internal/svc"
	"IM/pkg/constants"
	"context"
	"github.com/zeromicro/go-zero/core/logx"
)

type CreateGroupConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateGroupConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupConversationLogic {
	return &CreateGroupConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建群聊会话
func (l *CreateGroupConversationLogic) CreateGroupConversation(in *im.CreateGroupConversationReq) (*im.CreateGroupConversationResp, error) {
	_, err := NewSetUpUserConversationLogic(l.ctx, l.svcCtx).SetUpUserConversation(&im.SetUpUserConversationReq{
		SendId: in.CreatedId, RecvId: in.GroupId, ChatType: int32(constants.GroupChatType),
	})
	if err != nil {
		return nil, err
	}
	return &im.CreateGroupConversationResp{}, nil
}
