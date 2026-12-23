package handle

import (
	"context"

	"github.com/kouleen/gift-center/service"
	"github.com/kouleen/idl/kitex_gen/gift"
)

func QueryOrderPage(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderPageResponse, err error) {
	return service.QueryOrderPage(ctx, req)
}

func QueryOrderList(ctx context.Context, req *gift.GiftOrderRequest) (resp []*gift.GiftOrderResponse, err error) {
	return service.QueryOrderList(ctx, req)
}

func QueryOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderResponse, err error) {
	return service.QueryOrder(ctx, req)
}

func CreateOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return service.CreateOrder(ctx, req)
}

func UpdateOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return service.UpdateOrder(ctx, req)
}

func DeleteOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return service.DeleteOrder(ctx, req)
}
