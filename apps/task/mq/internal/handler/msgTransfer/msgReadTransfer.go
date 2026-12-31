package msgTransfer

import (
	"IM/apps/im/ws/ws"
	"IM/apps/social/rpc/socialclient"
	"IM/apps/task/mq/internal/svc"
	"IM/apps/task/mq/mq"
	"IM/pkg/constants"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"hash/crc32"
	"sync"
	"time"

	"github.com/zeromicro/go-queue/kq"
)

const (
	GroupMsgReadHandlerAtTransfer = iota
	GroupMsgReadHandlerDelayTransfer
)

type MsgReadTransfer struct {
	*baseMsgTransfer
	mu        sync.Mutex
	groupMsgs map[string]*groupMsgRead
	delay     time.Duration
	limit     int
	// 同一消费者按顺序持久化并提交快照，避免旧位图覆盖较新的待推送记录。
	reads [64]sync.Mutex
}

func NewMsgReadTransfer(svc *svc.ServiceContext) kq.ConsumeHandler {
	cfg := svc.Config.MsgReadHandler
	delay := time.Duration(cfg.GroupMsgReadRecordDelayTime) * time.Second
	if delay <= 0 {
		delay = time.Second
	}
	limit := cfg.GroupMsgReadRecordDelayCount
	if limit <= 0 {
		limit = 10
	}
	return &MsgReadTransfer{baseMsgTransfer: NewBaseMsgTransfer(svc), groupMsgs: make(map[string]*groupMsgRead), delay: delay, limit: limit}
}

func (m *MsgReadTransfer) Consume(key, value string) error {
	var data mq.MsgMarkRead
	if err := json.Unmarshal([]byte(value), &data); err != nil {
		return err
	}
	ctx := context.Background()
	if data.ChatType == constants.GroupChatType {
		users, err := m.svcCtx.Social.GroupUsers(ctx, &socialclient.GroupUsersReq{GroupId: data.RecvId})
		if err != nil {
			return err
		}
		member := false
		for _, u := range users.List {
			if u.UserId == data.SendId {
				member = true
				break
			}
		}
		if !member {
			return errors.New("读者不在群内")
		}
	}
	lock := &m.reads[crc32.ChecksumIEEE([]byte(data.ConversationId))%uint32(len(m.reads))]
	lock.Lock()
	defer lock.Unlock()
	records, err := m.UpdateChatLogRead(ctx, &data)
	if err != nil {
		return err
	}
	p := &ws.Push{ConversationId: data.ConversationId, ChatType: data.ChatType, SendId: data.SendId, RecvId: data.RecvId, ReadRecords: records, ContentType: constants.ConetntMakeRead}
	if data.ChatType == constants.GroupChatType && m.svcCtx.Config.MsgReadHandler.GroupMsgReadHandler == GroupMsgReadHandlerDelayTransfer {
		m.enqueue(p)
		return nil
	}
	return m.Transfer(ctx, p)
}

func (m *MsgReadTransfer) UpdateChatLogRead(ctx context.Context, data *mq.MsgMarkRead) (map[string]string, error) {
	if data.SendId == "" || data.RecvId == "" || data.ConversationId == "" || len(data.MsgIds) == 0 || len(data.MsgIds) > 100 {
		return nil, errors.New("无效的已读请求")
	}
	ids := make(map[string]bool)
	for _, id := range data.MsgIds {
		ids[id] = true
	}
	logs, err := m.svcCtx.ChatLogModel.ListByMsgIds(ctx, data.MsgIds)
	if err != nil {
		return nil, err
	}
	if len(logs) != len(ids) {
		return nil, errors.New("消息不存在")
	}
	for _, log := range logs {
		if log.ConversationId != data.ConversationId || log.ChatType != data.ChatType {
			return nil, errors.New("消息不属于该会话")
		}
		switch data.ChatType {
		case constants.SingleChatType:
			if log.RecvId != data.SendId || log.SendId != data.RecvId {
				return nil, errors.New("私聊回执双方不匹配")
			}
		case constants.GroupChatType:
			if log.RecvId != data.RecvId || data.RecvId != data.ConversationId {
				return nil, errors.New("群聊回执目标不匹配")
			}
		default:
			return nil, errors.New("无效聊天类型")
		}
	}
	records := make(map[string]string, len(logs))
	for _, log := range logs {
		bits, err := m.svcCtx.ChatLogModel.MarkRead(ctx, log, data.SendId)
		if err != nil {
			return nil, err
		}
		records[log.ID.Hex()] = base64.StdEncoding.EncodeToString(bits)
	}
	return records, nil
}
