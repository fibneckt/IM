package immodels

import (
	"IM/pkg/bitmap"
	"IM/pkg/constants"
	"context"
	"errors"
	"github.com/zeromicro/go-zero/core/stores/mon"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var _ ChatLogModel = (*customChatLogModel)(nil)

type (
	// ChatLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customChatLogModel.
	ChatLogModel interface {
		chatLogModel
		PrivateIDs(context.Context, string) ([]string, error)
		MarkRead(context.Context, *ChatLog, string) ([]byte, error)
		Page(context.Context, string, int64, int64, int64, string, bool) ([]*ChatLog, error)
	}

	customChatLogModel struct {
		*defaultChatLogModel
	}
)

// NewChatLogModel returns a model for the mongo.
func NewChatLogModel(url, db, collection string) ChatLogModel {
	conn := mon.MustNewModel(url, db, collection)
	return &customChatLogModel{
		defaultChatLogModel: newDefaultChatLogModel(conn),
	}
}

func MustChatLogModel(url, db string) ChatLogModel {
	return NewChatLogModel(url, db, "chat_log")
}

// 以读到的旧值为更新条件，多个消费者同时置位时重新读取并合并。
func (m *customChatLogModel) MarkRead(ctx context.Context, log *ChatLog, uid string) ([]byte, error) {
	for i := 0; i < 8; i++ {
		old := log.ReadRecords
		next := []byte{1}
		if log.ChatType == constants.GroupChatType {
			bits := bitmap.Load(append([]byte(nil), old...))
			bits.Set(uid)
			next = bits.Export()
		}
		result, err := m.conn.UpdateOne(ctx, bson.M{"_id": log.ID, "readRecords": old}, bson.M{"$set": bson.M{"readRecords": next}})
		if err != nil {
			return nil, err
		}
		if result.MatchedCount == 1 {
			return next, nil
		}
		log, err = m.FindOne(ctx, log.ID.Hex())
		if err != nil {
			return nil, err
		}
	}
	return nil, errors.New("已读记录并发更新冲突")
}

// 时间相同时按 ObjectID 继续翻页。历史倒序，离线增量正序。
func (m *customChatLogModel) Page(ctx context.Context, cid string, start, end, limit int64, cursor string, offline bool) ([]*ChatLog, error) {
	filter := bson.M{"conversationId": cid}
	op, order := "$lt", -1
	if offline {
		op, order = "$gt", 1
	}
	if cursor != "" {
		id, err := primitive.ObjectIDFromHex(cursor)
		if err != nil {
			return nil, ErrInvalidObjectId
		}
		filter["$or"] = bson.A{bson.M{"sendTime": bson.M{op: start}}, bson.M{"sendTime": start, "_id": bson.M{op: id}}}
	} else if start > 0 {
		filter["sendTime"] = bson.M{op: start}
	}
	if end > 0 {
		bound := "$gt"
		if offline {
			bound = "$lte"
		}
		filter["$and"] = bson.A{bson.M{"sendTime": bson.M{bound: end}}}
	}
	var logs []*ChatLog
	err := m.conn.Find(ctx, &logs, filter, options.Find().SetLimit(limit).SetSort(bson.D{{Key: "sendTime", Value: order}, {Key: "_id", Value: order}}))
	return logs, err
}

func (m *customChatLogModel) PrivateIDs(ctx context.Context, uid string) ([]string, error) {
	values, err := m.conn.Distinct(ctx, "conversationId", bson.M{"chatType": constants.SingleChatType, "$or": bson.A{bson.M{"sendId": uid}, bson.M{"recvId": uid}}})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(values))
	for _, v := range values {
		if id, ok := v.(string); ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
