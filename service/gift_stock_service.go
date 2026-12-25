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

func QueryStockPage(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockPageResponse, err error) {
	list, total, err := repository.QueryStockPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftStockResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &gift.GiftStockPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryStockList(ctx context.Context, req *gift.GiftStockRequest) (resp []*gift.GiftStockResponse, err error) {
	list, err := repository.QueryStockList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftStockResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryStock(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockResponse, err error) {
	item, err := repository.QueryStockById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GiftStock{
		ID:          id,
		GiftId:      req.GetId(),
		Unlimited:   req.Unlimited,
		TotalStock:  req.GetTotalStock(),
		RemainStock: req.GetRemainStock(),
		Remark:      req.GetRemark(),
		CreatedBy:   ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateStock(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryStockById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.GiftId = req.GetGiftId()
	item.Unlimited = req.Unlimited
	item.TotalStock = req.GetTotalStock()
	item.RemainStock = req.GetRemainStock()
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateStock(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	if err = repository.BatchDeleteStock(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
