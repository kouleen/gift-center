package service

import (
	"context"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/repository"
	"github.com/kouleen/idl/kitex_gen/gift"
)

func QueryEffectPage(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectPageResponse, err error) {
	list, total, err := repository.QueryEffectPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftEffectResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &gift.GiftEffectPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryEffectList(ctx context.Context, req *gift.GiftEffectRequest) (resp []*gift.GiftEffectResponse, err error) {
	list, err := repository.QueryEffectList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftEffectResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectResponse, err error) {
	item, err := repository.QueryEffectById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GiftEffect{
		ID:           id,
		GiftId:       req.GetGiftId(),
		EffectType:   req.EffectType,
		EffectUrl:    req.GetEffectUrl(),
		Duration:     req.Duration,
		ComboEnabled: req.ComboEnabled,
		ComboMax:     req.ComboMax,
		Priority:     req.Priority,
		Status:       req.Status,
		Remark:       req.GetRemark(),
		CreatedBy:    ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateEffect(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryEffectById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.GiftId = req.GetGiftId()
	item.EffectType = req.EffectType
	item.EffectUrl = req.GetEffectUrl()
	item.Duration = req.Duration
	item.ComboEnabled = req.ComboEnabled
	item.ComboMax = req.ComboMax
	item.Priority = req.Priority
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateEffect(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	if err = repository.BatchDeleteEffect(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
