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

func QueryCategoryPage(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryPageResponse, err error) {
	list, total, err := repository.QueryCategoryPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftCategoryResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &gift.GiftCategoryPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryCategoryList(ctx context.Context, req *gift.GiftCategoryRequest) (resp []*gift.GiftCategoryResponse, err error) {
	list, err := repository.QueryCategoryList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*gift.GiftCategoryResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryResponse, err error) {
	item, err := repository.QueryCategoryById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.GiftCategory{
		ID:           id,
		CategoryName: req.GetCategoryName(),
		ParentId:     req.GetParentId(),
		Sort:         req.Sort,
		Status:       req.Status,
		Remark:       req.GetRemark(),
		CreatedBy:    ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateCategory(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryCategoryById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.CategoryName = req.GetCategoryName()
	item.ParentId = req.GetParentId()
	item.Sort = req.Sort
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateCategory(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	if err = repository.BatchDeleteCategory(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
