// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package friend

import (
	"context"

	"IM/apps/social/api/internal/svc"
	"IM/apps/social/api/internal/types"
	"IM/apps/social/rpc/social"
	"IM/apps/user/rpc/userclient"
	"IM/pkg/ctxdata"

	"github.com/zeromicro/go-zero/core/logx"
)

type FriendPutInListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 好友申请列表
func NewFriendPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInListLogic {
	return &FriendPutInListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FriendPutInListLogic) FriendPutInList(req *types.FriendPutInListReq) (resp *types.FriendPutInListResp, err error) {
	uid := ctxdata.GetUid(l.ctx)

	friendsPutins, err := l.svcCtx.Social.FriendPutInList(l.ctx, &social.FriendPutInListReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	if len(friendsPutins.List) == 0 {
		return &types.FriendPutInListResp{}, nil
	}

	// 根据好友申请id获取好友申请列表
	friendPutinIds := make([]string, 0, len(friendsPutins.List))
	for _, i := range friendsPutins.List {
		friendPutinIds = append(friendPutinIds, i.UserId)
	}
	users, err := l.svcCtx.User.FindUser(l.ctx, &userclient.FindUserReq{
		Ids: friendPutinIds,
	})
	if err != nil {
		return &types.FriendPutInListResp{}, nil
	}
	userRecords := make(map[string]*userclient.UserEntity, len(users.User))
	for i, _ := range users.User {
		userRecords[users.User[i].Id] = users.User[i]
	}
	respList := make([]*types.FriendRequests, 0, len(friendsPutins.List))
	for _, v := range friendsPutins.List {
		friendRequest := &types.FriendRequests{
			Id:           int64(v.Id),
			UserId:       v.UserId,
			ReqUid:       v.ReqUid,
			ReqMsg:       v.ReqMsg,
			ReqTime:      v.ReqTime,
			HandleResult: int(v.HandleResult),
		}

		if u, ok := userRecords[v.UserId]; ok {
			friendRequest.Nickname = u.Nickname
			friendRequest.Avatar = u.Avatar
			friendRequest.HandleResult = int(v.HandleResult)
		}
		respList = append(respList, friendRequest)
	}

	return &types.FriendPutInListResp{
		List: respList,
	}, nil
}
