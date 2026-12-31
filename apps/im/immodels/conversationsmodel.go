package immodels

import (
	"context"
	"github.com/zeromicro/go-zero/core/stores/mon"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var _ ConversationsModel = (*customConversationsModel)(nil)

type (
	// ConversationsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customConversationsModel.
	ConversationsModel interface {
		conversationsModel
		Ensure(context.Context, string, *Conversation) error
	}

	customConversationsModel struct {
		*defaultConversationsModel
	}
)

// NewConversationsModel returns a model for the mongo.
func NewConversationsModel(url, db, collection string) ConversationsModel {
	conn := mon.MustNewModel(url, db, collection)
	return &customConversationsModel{
		defaultConversationsModel: newDefaultConversationsModel(conn),
	}
}

func MustConversationsModel(url, db string) ConversationsModel {
	return NewConversationsModel(url, db, "conversations")
}

// 只补充缺失的条目，保留其他会话和已有的个人进度。
func (m *customConversationsModel) Ensure(ctx context.Context, uid string, c *Conversation) error {
	_, err := m.conn.UpdateOne(ctx, bson.M{"userId": uid}, bson.M{"$setOnInsert": bson.M{"userId": uid}}, options.Update().SetUpsert(true))
	if err != nil {
		return err
	}
	key := "conversationList." + c.ConversationId
	_, err = m.conn.UpdateOne(ctx, bson.M{"userId": uid, key: bson.M{"$exists": false}}, bson.M{"$set": bson.M{key: c}})
	return err
}
