package logic

import (
	"IM/apps/im/immodels"
	"IM/apps/im/rpc/im"
	"IM/apps/im/rpc/internal/svc"
	"context"
	"errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetChatLogLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetChatLogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChatLogLogic {
	return &GetChatLogLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取会话记录
// 根据传递的数据时间节点获取
func (l *GetChatLogLogic) GetChatLog(in *im.GetChatLogReq) (*im.GetChatLogResp, error) {
	if in.UserId == "" || in.ConversationId == "" || in.StartSendTime < 0 || in.EndSendTime < 0 || in.Count < 0 || (in.CursorId != "" && in.StartSendTime == 0) {
		return nil, errors.New("无效消息查询")
	}
	if privatePeer(in.ConversationId, in.UserId) == "" {
		if err := requireGroup(l.ctx, l.svcCtx, in.UserId, in.ConversationId); err != nil {
			return nil, err
		}
	}
	if in.MsgId != "" {
		row, err := l.svcCtx.ChatLogModel.FindOne(l.ctx, in.MsgId)
		if err != nil {
			return nil, err
		}
		if row.ConversationId != in.ConversationId {
			return nil, immodels.ErrNotFound
		}
		return &im.GetChatLogResp{List: []*im.ChatLog{chatMessage(row)}}, nil
	}
	count := in.Count
	if count == 0 || count > immodels.DefaultChatLogLimit {
		count = immodels.DefaultChatLogLimit
	}
	rows, err := l.svcCtx.ChatLogModel.Page(l.ctx, in.ConversationId, in.StartSendTime, in.EndSendTime, count+1, in.CursorId, in.Offline)
	if err != nil {
		return nil, err
	}
	result := &im.GetChatLogResp{HasMore: int64(len(rows)) > count}
	if result.HasMore {
		rows = rows[:count]
	}
	for _, row := range rows {
		result.List = append(result.List, chatMessage(row))
	}
	return result, nil
}

func chatMessage(row *immodels.ChatLog) *im.ChatLog {
	return &im.ChatLog{Id: row.ID.Hex(), ConversationId: row.ConversationId, SendId: row.SendId, RecvId: row.RecvId, MsgType: int32(row.MsgType), MsgContent: row.MsgContent, ChatType: int32(row.ChatType), SendTime: row.SendTime, ReadRecords: row.ReadRecords}
}
