package logic

import (
	"IM/apps/im/immodels"
	"IM/apps/im/rpc/im"
	"IM/apps/im/rpc/internal/svc"
	"IM/apps/social/rpc/socialclient"
	"IM/pkg/constants"
	"context"
	"errors"
	"github.com/zeromicro/go-zero/core/logx"
	"strings"
)

type GetConversationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationsLogic {
	return &GetConversationsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取会话
func (l *GetConversationsLogic) GetConversations(in *im.GetConversationReq) (*im.GetConversationResp, error) {
	uid := in.UserId
	if uid == "" {
		return nil, errors.New("缺少用户 ID")
	}
	list := make(map[string]*im.Conversation)
	personal, err := l.svcCtx.ConversationsModel.FindByUserId(l.ctx, uid)
	if err != nil && !errors.Is(err, immodels.ErrNotFound) {
		return nil, err
	}
	if personal != nil {
		for id, c := range personal.ConversationList {
			peer := privatePeer(id, uid)
			if c != nil && peer != "" && c.ChatType == constants.SingleChatType {
				list[id] = &im.Conversation{ConversationId: id, ChatType: int32(c.ChatType), TargetId: peer, IsShow: c.IsShow, Seq: c.Seq, Read: int32(c.Total)}
			}
		}
	}
	// 兼容接入会话列表前已经落库的私聊。
	old, err := l.svcCtx.ChatLogModel.PrivateIDs(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	for _, id := range old {
		if peer := privatePeer(id, uid); peer != "" && list[id] == nil {
			list[id] = &im.Conversation{ConversationId: id, ChatType: int32(constants.SingleChatType), TargetId: peer, IsShow: true}
		}
	}
	// 以当前群成员关系为准，避免退群后仍返回群消息。
	groups, err := l.svcCtx.Social.GroupList(l.ctx, &socialclient.GroupListReq{UserId: uid})
	if err != nil {
		return nil, err
	}
	for _, g := range groups.List {
		c := &im.Conversation{ConversationId: g.Id, TargetId: g.Id, ChatType: int32(constants.GroupChatType), IsShow: true}
		if personal != nil {
			if saved := personal.ConversationList[g.Id]; saved != nil {
				c.Seq = saved.Seq
				c.Read = int32(saved.Total)
			}
		}
		list[g.Id] = c
	}
	ids := make([]string, 0, len(list))
	for id := range list {
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		summaries, err := l.svcCtx.ConversationModel.ListByConversationIds(l.ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, summary := range summaries {
			c := list[summary.ConversationId]
			if c == nil {
				continue
			}
			c.Total = int32(summary.Total)
			if c.Total > c.Read {
				c.ToRead = c.Total - c.Read
				c.IsShow = true
			}
			if summary.Msg != nil && !summary.Msg.ID.IsZero() {
				c.Msg = chatMessage(summary.Msg)
			}
		}
	}
	return &im.GetConversationResp{ConversationList: list}, nil
}

func privatePeer(id, uid string) string {
	a, b, ok := strings.Cut(id, "_")
	if !ok || a == "" || b == "" || strings.Contains(b, "_") {
		return ""
	}
	if uid == a {
		return b
	}
	if uid == b {
		return a
	}
	return ""
}

func requireGroup(ctx context.Context, s *svc.ServiceContext, uid, id string) error {
	members, err := s.Social.GroupUsers(ctx, &socialclient.GroupUsersReq{GroupId: id})
	if err != nil {
		return err
	}
	for _, m := range members.List {
		if m.UserId == uid {
			return nil
		}
	}
	return errors.New("无权访问该群")
}
