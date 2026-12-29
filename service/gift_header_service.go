package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/client"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/repository"
	"github.com/kouleen/idl/kitex_gen/gift"
	"github.com/kouleen/idl/kitex_gen/rpc"
	"github.com/kouleen/idl/kitex_gen/workflow"
)

func QueryHeaderPage(ctx context.Context, req *gift.GiftHeaderRequest) (resp *gift.GiftHeaderPageResponse, err error) {
	list, total, err := repository.QueryHeaderPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftHeaderResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &gift.GiftHeaderPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryHeaderList(ctx context.Context, req *gift.GiftHeaderRequest) (resp []*gift.GiftHeaderResponse, err error) {
	list, err := repository.QueryHeaderList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftHeaderResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp *gift.GiftHeaderResponse, err error) {
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GiftHeader{
		ID:             id,
		GiftName:       req.GetGiftName(),
		CategoryId:     req.GetCategoryId(),
		GiftIcon:       req.GetGiftIcon(),
		GiftImage:      req.GetGiftImage(),
		Price:          req.GetPrice(),
		Sort:           req.Sort,
		WorkflowStatus: req.WorkflowStatus,
		FlowNo:         req.GetFlowNo(),
		Status:         req.Status,
		Remark:         req.GetRemark(),
		CreatedBy:      ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateHeader(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func CommitHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	process, err := client.GetWorkflowRpc(ctx).SaveWorkflowProcess(ctx, &workflow.WorkflowProcessRequest{
		Module:   rpc.GIFT_RPC_SERVER,
		Business: item.TableName(),
		TradeNo:  strconv.FormatInt(item.ID, 10),
		Remark:   req.GetRemark(),
	})
	if err != nil {
		return
	}
	item.FlowNo = process.GetFlowNo()
	workflowStatus := req.GetWorkflowStatus() + 1
	item.WorkflowStatus = &workflowStatus
	item.GiftName = req.GetGiftName()
	item.CategoryId = req.GetCategoryId()
	item.GiftIcon = req.GetGiftIcon()
	item.GiftImage = req.GetGiftImage()
	item.Price = req.GetPrice()
	item.Sort = req.Sort
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.GiftName = req.GetGiftName()
	item.CategoryId = req.GetCategoryId()
	item.GiftIcon = req.GetGiftIcon()
	item.GiftImage = req.GetGiftImage()
	item.Price = req.GetPrice()
	item.Sort = req.Sort
	workflowStatus := int8(0)
	item.WorkflowStatus = &workflowStatus
	item.FlowNo = req.GetFlowNo()
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateHeaderStatus(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryHeaderById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.Status = req.Status
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	itemList, err := repository.QueryHeaderByIdList(ctx, req.GetIdList())
	if len(itemList) == 0 {
		return false, nil
	}
	for _, item := range itemList {
		status := item.Status
		if *status == int8(1) || *status == int8(2) {
			return false, errors.New("gift del error")
		}
	}
	if err = repository.BatchDeleteHeader(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}

func ReviewHeader(ctx context.Context, req *gift.GiftHeaderRequest) (err error) {
	now := time.Now()
	item, err := repository.QueryHeaderByFlowNo(ctx, req.GetFlowNo())
	if err != nil {
		return
	}
	if item == nil {
		return errors.New("no such flow no")
	}
	// 状态不是审批中
	if *item.WorkflowStatus != modle.REVIEW {
		return errors.New("incorrect status")
	}
	// 审核通过将礼物上架
	if req.GetStatus() == modle.APPROVED {
		status := int8(1)
		item.Status = &status
	}
	item.WorkflowStatus = req.Status
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateHeader(ctx, item); err != nil {
		return err
	}
	return nil
}
