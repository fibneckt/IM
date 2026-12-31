package msgTransfer

import (
	"IM/apps/im/immodels"
	"IM/apps/im/ws/ws"
	"IM/apps/task/mq/internal/svc"
	"IM/apps/task/mq/mq"
	"IM/pkg/bitmap"
	"IM/pkg/constants"
	"context"
	"encoding/json"
)

type MsgChatTransfer struct {
	*baseMsgTransfer
}

func (m *MsgChatTransfer) Consume(key, value string) error {

	var (
		data mq.MsgChatTransfer
		ctx  = context.Background()
	)

	if err := json.Unmarshal([]byte(value), &data); err != nil {
		return err
	}

	// 记录数据
	dataID, err := m.addChatLog(ctx, &data)
	if err != nil {
		return err
	}

	// 推送发送
	return m.Transfer(ctx, &ws.Push{
		MsgId:          dataID,
		ConversationId: data.ConversationId,
		ChatType:       data.ChatType,
		SendId:         data.SendId,
		RecvId:         data.RecvId,
		SendTime:       data.SendTime,
		MType:          data.MType,
		Content:        data.Content,
		RecvIds:        data.RecvIds,
	})
}

// 消费者
func NewMsgChatTransfer(svc *svc.ServiceContext) *MsgChatTransfer {
	return &MsgChatTransfer{
		NewBaseMsgTransfer(svc),
	}
}

func (m *MsgChatTransfer) addChatLog(ctx context.Context, data *mq.MsgChatTransfer) (string, error) {
	// 记录消息
	chatLog := immodels.ChatLog{
		ConversationId: data.ConversationId,
		SendId:         data.SendId,
		RecvId:         data.RecvId,
		ChatType:       data.ChatType,
		MsgFrom:        0,
		MsgType:        data.MType,
		MsgContent:     data.Content,
		SendTime:       data.SendTime,
	}

	if data.ChatType == constants.GroupChatType {
		readRecords := bitmap.NewBitmap(0)
		readRecords.Set(chatLog.SendId)
		chatLog.ReadRecords = readRecords.Export()
	}

	err := m.svcCtx.ChatLogModel.Insert(ctx, &chatLog)
	if err != nil {
		return "", err
	}
	return chatLog.ID.Hex(), m.svcCtx.ConversationModel.UpdateMsg(ctx, &chatLog)
}
