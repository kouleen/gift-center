package handle

import (
	"context"

	"github.com/kouleen/gift-center/service"
	"github.com/kouleen/idl/kitex_gen/gift"
)

func QueryStockPage(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockPageResponse, err error) {
	return service.QueryStockPage(ctx, req)
}

func QueryStockList(ctx context.Context, req *gift.GiftStockRequest) (resp []*gift.GiftStockResponse, err error) {
	return service.QueryStockList(ctx, req)
}

func QueryStock(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockResponse, err error) {
	return service.QueryStock(ctx, req)
}

func CreateStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return service.CreateStock(ctx, req)
}

func UpdateStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return service.UpdateStock(ctx, req)
}

func DeleteStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return service.DeleteStock(ctx, req)
}
