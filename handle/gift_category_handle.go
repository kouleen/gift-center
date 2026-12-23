package handle

import (
	"context"

	"github.com/kouleen/gift-center/service"
	"github.com/kouleen/idl/kitex_gen/gift"
)

func QueryCategoryPage(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryPageResponse, err error) {
	return service.QueryCategoryPage(ctx, req)
}

func QueryCategoryList(ctx context.Context, req *gift.GiftCategoryRequest) (resp []*gift.GiftCategoryResponse, err error) {
	return service.QueryCategoryList(ctx, req)
}

func QueryCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryResponse, err error) {
	return service.QueryCategory(ctx, req)
}

func CreateCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return service.CreateCategory(ctx, req)
}

func UpdateCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return service.UpdateCategory(ctx, req)
}

func DeleteCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return service.DeleteCategory(ctx, req)
}
