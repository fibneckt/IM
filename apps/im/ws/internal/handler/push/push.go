package push

import (
	"IM/apps/im/ws/internal/svc"
	"IM/apps/im/ws/websocket"
	"IM/apps/im/ws/ws"
	"IM/pkg/constants"
	"encoding/json"
	"errors"
	"strconv"
)

func Push(_ *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		// 只接受 MQ 使用的系统 JWT，不信任请求体中的 form_id。
		if conn.Uid != constants.REDIS_SYSTEM_ROOT_TOKEN {
			srv.Send(websocket.NewErrMessage(errors.New("禁止调用内部推送")), conn)
			return
		}
		var p ws.Push
		raw, ok := msg.Data.(json.RawMessage)
		if !ok {
			srv.Errorf("missing push payload")
			return
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			srv.Errorf("decode push: %v", err)
			return
		}
		send := func(uid string) {
			if err := single(srv, &p, uid); err != nil {
				srv.Errorf("push to %s: %v", uid, err)
			}
		}
		switch p.ChatType {
		case constants.SingleChatType:
			send(p.RecvId)
		case constants.GroupChatType:
			for _, id := range p.RecvIds {
				uid := id
				srv.Schedule(func() { send(uid) })
			}
		}
	}
}

func single(srv *websocket.Server, p *ws.Push, uid string) error {
	if p.ContentType == constants.ConetntMakeRead {
		msg := websocket.NewMessage(p.SendId, ws.Receipt{ConversationId: p.ConversationId, ChatType: p.ChatType, ContentType: p.ContentType, ReadRecords: p.ReadRecords})
		msg.Method = "conversation.markread"
		return srv.SendByUserId(msg, uid)
	}
	msg := websocket.NewMessage(p.SendId, &ws.Chat{
		MsgId: p.MsgId, SenderId: p.SendId, ResvId: p.RecvId,
		ConversationId: p.ConversationId, ChatType: p.ChatType, SendTime: p.SendTime, SendTimeNs: strconv.FormatInt(p.SendTime, 10),
		Msg: ws.Msg{MType: p.MType, Content: p.Content},
	})
	msg.Id = p.MsgId
	msg.Method = "conversation.chat"
	return srv.SendByUserId(msg, uid)
}
