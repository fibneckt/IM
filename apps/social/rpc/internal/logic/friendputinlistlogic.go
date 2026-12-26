package logic

import (
	"context"

	"IM/pkg/xerr"
	"IM/apps/social/rpc/internal/svc"
	"IM/apps/social/rpc/social"

	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type FriendPutInListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFriendPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInListLogic {
	return &FriendPutInListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *FriendPutInListLogic) FriendPutInList(in *social.FriendPutInListReq) (*social.FriendPutInListResp, error) {
	friendPutInsList, err := l.svcCtx.FriendRequestsModel.ListNoHandler(l.ctx,in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "find friend put in list by uiid err %v req %v", err, in.UserId)
	}

	var respList []*social.FriendRequests
	copier.Copy(&respList, &friendPutInsList)

	return &social.FriendPutInListResp{
		List: respList,
	}, nil
}
