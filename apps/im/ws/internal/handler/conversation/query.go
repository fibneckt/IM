package conversation

import (
	"context"
	"errors"
	"strconv"
	"time"

	"IM/apps/im/rpc/imclient"
	"IM/apps/im/ws/internal/svc"
	"IM/apps/im/ws/websocket"
	"github.com/mitchellh/mapstructure"
)

type pageRequest struct {
	ConversationID string `mapstructure:"conversationId"`
	Start          string `mapstructure:"startSendTime"`
	End            string `mapstructure:"endSendTime"`
	Cursor         string `mapstructure:"cursorId"`
	Count          int64  `mapstructure:"count"`
}

type chatItem struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	SendID         string `json:"sendId"`
	RecvID         string `json:"recvId"`
	ChatType       int32  `json:"chatType"`
	MsgType        int32  `json:"msgType"`
	Content        string `json:"msgContent"`
	SendTime       string `json:"sendTime"`
	ReadRecords    []byte `json:"readRecords"`
}

func item(row *imclient.ChatLog) *chatItem {
	if row == nil {
		return nil
	}
	return &chatItem{ID: row.Id, ConversationID: row.ConversationId, SendID: row.SendId, RecvID: row.RecvId, ChatType: row.ChatType, MsgType: row.MsgType, Content: row.MsgContent, SendTime: strconv.FormatInt(row.SendTime, 10), ReadRecords: row.ReadRecords}
}

func Query(s *svc.ServiceContext) websocket.HandlerFunc {
	return func(server *websocket.Server, conn *websocket.Conn, req *websocket.Message) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		data, err := query(ctx, s, conn.Uid, req)
		resp := &websocket.Message{FrameType: websocket.FrameData, Id: req.Id, Method: req.Method, Data: data}
		if err != nil {
			server.Errorf("%s: %v", req.Method, err)
			resp.FrameType = websocket.FrameErr
			resp.Data = "查询失败，请检查会话权限和分页参数"
		}
		if err := server.Send(resp, conn); err != nil {
			server.Errorf("query response: %v", err)
		}
	}
}

func query(ctx context.Context, s *svc.ServiceContext, uid string, req *websocket.Message) (any, error) {
	if req.Method == "conversation.list" {
		result, err := s.Im.GetConversations(ctx, &imclient.GetConversationReq{UserId: uid})
		if err != nil {
			return nil, err
		}
		list := make(map[string]any, len(result.ConversationList))
		for id, c := range result.ConversationList {
			list[id] = map[string]any{"conversationId": id, "chatType": c.ChatType, "targetId": c.TargetId, "isShow": c.IsShow, "total": c.Total, "seq": c.Seq, "msg": item(c.Msg)}
		}
		return map[string]any{"conversationList": list}, nil
	}
	var p pageRequest
	if err := mapstructure.Decode(req.Data, &p); err != nil {
		return nil, err
	}
	if p.ConversationID == "" || p.Count < 0 || p.Count > 100 {
		return nil, errors.New("无效会话或分页数量")
	}
	parse := func(v string) (int64, error) {
		if v == "" {
			return 0, nil
		}
		return strconv.ParseInt(v, 10, 64)
	}
	start, err := parse(p.Start)
	if err != nil {
		return nil, err
	}
	end, err := parse(p.End)
	if err != nil {
		return nil, err
	}
	logs, err := s.Im.GetChatLog(ctx, &imclient.GetChatLogReq{UserId: uid, ConversationId: p.ConversationID, StartSendTime: start, EndSendTime: end, Count: p.Count, CursorId: p.Cursor, Offline: req.Method == "conversation.offline"})
	if err != nil {
		return nil, err
	}
	list := make([]*chatItem, 0, len(logs.List))
	for _, row := range logs.List {
		list = append(list, item(row))
	}
	result := map[string]any{"list": list, "hasMore": logs.HasMore, "conversationId": p.ConversationID}
	if len(list) > 0 {
		last := list[len(list)-1]
		result["next"] = map[string]string{"startSendTime": last.SendTime, "cursorId": last.ID}
	}
	return result, nil
}
