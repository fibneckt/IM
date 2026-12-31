package logic

import (
	"IM/apps/im/immodels"
	"IM/apps/im/rpc/im"
	"IM/apps/im/rpc/internal/svc"
	"IM/pkg/constants"
	"IM/pkg/wuid"
	"context"
	"errors"
	"github.com/zeromicro/go-zero/core/logx"
	"strings"
)

type SetUpUserConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetUpUserConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetUpUserConversationLogic {
	return &SetUpUserConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 建立会话：群聊，私聊
func (l *SetUpUserConversationLogic) SetUpUserConversation(in *im.SetUpUserConversationReq) (*im.SetUpUserConversationResp, error) {
	kind := constants.ChatType(in.ChatType)
	if in.SendId == "" || in.RecvId == "" || strings.ContainsAny(in.SendId+in.RecvId, ".$_\x00") {
		return nil, errors.New("无效会话成员")
	}
	id := in.RecvId
	switch kind {
	case constants.SingleChatType:
		id = wuid.CombineId(in.SendId, in.RecvId)
	case constants.GroupChatType:
		if err := requireGroup(l.ctx, l.svcCtx, in.SendId, id); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("无效会话类型")
	}
	ensure := func(uid string, show bool) error {
		return l.svcCtx.ConversationsModel.Ensure(l.ctx, uid, &immodels.Conversation{ConversationId: id, ChatType: kind, IsShow: show})
	}
	if err := ensure(in.SendId, true); err != nil {
		return nil, err
	}
	if kind == constants.SingleChatType {
		if err := ensure(in.RecvId, false); err != nil {
			return nil, err
		}
	}
	return &im.SetUpUserConversationResp{}, nil
}
