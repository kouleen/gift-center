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

func QueryOrderPage(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderPageResponse, err error) {
	list, total, err := repository.QueryOrderPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftOrderResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &gift.GiftOrderPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryOrderList(ctx context.Context, req *gift.GiftOrderRequest) (resp []*gift.GiftOrderResponse, err error) {
	list, err := repository.QueryOrderList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftOrderResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderResponse, err error) {
	item, err := repository.QueryOrderById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GiftOrder{
		ID:         id,
		OrderNo:    req.GetOrderNo(),
		GiftId:     req.GetGiftId(),
		GiftName:   req.GetGiftName(),
		GiftPrice:  req.GetGiftPrice(),
		SenderId:   req.GetSenderId(),
		ReceiverId: req.GetReceiverId(),
		RoomId:     req.GetRoomId(),
		Quantity:   req.Quantity,
		TotalPrice: req.GetGiftPrice() * int64(req.GetQuantity()),
		Remark:     req.GetRemark(),
		CreatedBy:  ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateOrder(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryOrderById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.OrderNo = req.GetOrderNo()
	item.GiftId = req.GetGiftId()
	item.GiftName = req.GetGiftName()
	item.GiftPrice = req.GetGiftPrice()
	item.SenderId = req.GetSenderId()
	item.ReceiverId = req.GetReceiverId()
	item.RoomId = req.GetRoomId()
	item.Quantity = req.Quantity
	item.TotalPrice = req.GetGiftPrice() * int64(req.GetQuantity())
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateOrder(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	if err = repository.BatchDeleteOrder(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
