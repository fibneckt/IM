package models

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserModel = (*customUserModel)(nil)

type (
	// UserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserModel.
	UserModel interface {
		userModel
		ListByIds(ctx context.Context, ids []string) ([]*User, error)
		ListByName(ctx context.Context, name string) ([]*User, error)
	}

	customUserModel struct {
		*defaultUserModel
	}
)

func (m *customUserModel) ListByIds(ctx context.Context, ids []string) ([]*User, error) {
	query := fmt.Sprintf("select %s from %s where `id` in ('%s') ", userRows, m.table, strings.Join(ids, ","))

	var resp []*User
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query)
	switch err {
	case nil:
		return resp, nil
	default:
		return nil, err
	}
}

func (m *customUserModel) ListByName(ctx context.Context, name string) ([]*User, error){
	query := fmt.Sprintf("select %s from %s where `nickname` like ?", userRows, m.table)

	var resp []*User
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, fmt.Sprint(name, "%", name, "%"))
	switch err {
	case nil:
		return resp, nil
	default:
		return nil, err
	}
}

// NewUserModel returns a model for the database table.
func NewUserModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserModel {
	return &customUserModel{
		defaultUserModel: newUserModel(conn, c, opts...),
	}
}
