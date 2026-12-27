package push

import (
	"IM/apps/im/ws/internal/svc"
	"IM/apps/im/ws/websocket"
	"IM/apps/im/ws/ws"
	"IM/pkg/constants"

	"github.com/mitchellh/mapstructure"
)

func Push(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.Push
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Errorf("decode push message failed: %v", err)
			if sendErrr := srv.Send(websocket.NewErrMessage(err), conn); sendErrr != nil {
				srv.Errorf("send error response failed: %v", sendErrr)
			}
			return
		}

		switch data.ChatType {
		case constants.SingleChatType:
			single(srv, &data, data.RecvId)
		case constants.GroupChatType:
			group(srv, &data)
		}

	}
}

// 私聊
// 多线程下群聊
func single(srv *websocket.Server, data *ws.Push, recvId string) error {
	msg := websocket.NewMessage(data.ConversationId, &ws.Chat{
		ConversationId: data.ConversationId,
		ChatType: data.ChatType,
		SendTime: data.SendTime,
		Msg: ws.Msg{
			MType: data.MType,
			Content: data.Content,
		},
	})
	return srv.SendByUserId(msg, recvId)
}

func group(srv *websocket.Server, data *ws.Push) error {
	for _, id := range data.RecvIds {
		func(id string) {
			srv.Schedule(func() {
				if err := single(srv, data, id); err != nil {
					srv.Errorf(
						"group push failed, recvId: %s, err: %v",
						id, err,
					)
				}
			})
		}(id)
	}
	return nil
}
