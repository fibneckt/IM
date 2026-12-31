package conversation

import (
	"IM/apps/im/rpc/imclient"
	"IM/apps/im/ws/internal/svc"
	"IM/apps/im/ws/websocket"
	"IM/apps/im/ws/ws"
	"IM/apps/task/mq/mq"
	"IM/pkg/constants"
	"IM/pkg/wuid"
	"context"
	"errors"
	"time"

	"github.com/mitchellh/mapstructure"
)

func Chat(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		// 私聊
		var data ws.Chat
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}

		if data.ResvId == "" {
			srv.Send(websocket.NewErrMessage(errors.New("缺少接收者")), conn)
			return
		}
		_, err := svc.Im.SetUpUserConversation(context.Background(), &imclient.SetUpUserConversationReq{SendId: conn.Uid, RecvId: data.ResvId, ChatType: int32(data.ChatType)})
		if err != nil {
			srv.Errorf("setup conversation: %v", err)
			srv.Send(websocket.NewErrMessage(errors.New("无法建立会话")), conn)
			return
		}
		switch data.ChatType {
		case constants.SingleChatType:
			data.ConversationId = wuid.CombineId(conn.Uid, data.ResvId)
		case constants.GroupChatType:
			data.ConversationId = data.ResvId
		}

		err = svc.MsgChatTransferClient.Push(&mq.MsgChatTransfer{
			ConversationId: data.ConversationId,
			ChatType:       data.ChatType,
			SendId:         conn.Uid,
			RecvId:         data.ResvId,
			SendTime:       time.Now().UnixNano(),
			MType:          data.Msg.MType,
			Content:        data.Msg.Content,
		})
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}
	}
}

func MarkRead(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		// 已读未读处理
		var data ws.MarkRead
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}
		if len(data.MsgIds) == 0 || len(data.MsgIds) > 100 {
			srv.Send(websocket.NewErrMessage(errors.New("每次提交 1 至 100 个消息 ID")), conn)
			return
		}
		switch data.ChatType {
		case constants.SingleChatType:
			if data.RecvId == "" || data.ConversationId != wuid.CombineId(conn.Uid, data.RecvId) {
				srv.Send(websocket.NewErrMessage(errors.New("私聊会话不匹配")), conn)
				return
			}
		case constants.GroupChatType:
			data.RecvId = data.ConversationId
		default:
			srv.Send(websocket.NewErrMessage(errors.New("无效聊天类型")), conn)
			return
		}
		// 将消息抛给消息队列
		err := svc.MsgReadTransferClient.Push(&mq.MsgMarkRead{
			ChatType:       data.ChatType,
			ConversationId: data.ConversationId,
			RecvId:         data.RecvId,
			SendId:         conn.Uid,
			MsgIds:         data.MsgIds,
		})
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}
	}
}
