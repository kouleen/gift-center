package main

import (
	"context"

	"github.com/kouleen/gift-center/handle"
	"github.com/kouleen/idl/kitex_gen/gift"
)

// GiftServiceImpl implements the last service interface defined in the IDL.
type GiftServiceImpl struct{}

// QueryGiftHeaderPage implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftHeaderPage(ctx context.Context, req *gift.GiftHeaderRequest) (resp *gift.GiftHeaderPageResponse, err error) {
	return handle.QueryHeaderPage(ctx, req)
}

// QueryGiftHeaderList implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftHeaderList(ctx context.Context, req *gift.GiftHeaderRequest) (resp []*gift.GiftHeaderResponse, err error) {
	return handle.QueryHeaderList(ctx, req)
}

// QueryGiftHeader implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp *gift.GiftHeaderResponse, err error) {
	return handle.QueryHeader(ctx, req)
}

// CreateGiftHeader implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) CreateGiftHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	return handle.CreateHeader(ctx, req)
}

func (s *GiftServiceImpl) CommitGiftHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	return handle.CommitHeader(ctx, req)
}

// UpdateGiftHeaderStatus implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftHeaderStatus(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	return handle.UpdateHeaderStatus(ctx, req)
}

// UpdateGiftHeader implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	return handle.UpdateHeader(ctx, req)
}

// DeleteGiftHeader implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) DeleteGiftHeader(ctx context.Context, req *gift.GiftHeaderRequest) (resp bool, err error) {
	return handle.DeleteHeader(ctx, req)
}

// QueryGiftCategoryPage implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftCategoryPage(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryPageResponse, err error) {
	return handle.QueryCategoryPage(ctx, req)
}

// QueryGiftCategoryList implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftCategoryList(ctx context.Context, req *gift.GiftCategoryRequest) (resp []*gift.GiftCategoryResponse, err error) {
	return handle.QueryCategoryList(ctx, req)
}

// QueryGiftCategory implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp *gift.GiftCategoryResponse, err error) {
	return handle.QueryCategory(ctx, req)
}

// CreateGiftCategory implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) CreateGiftCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return handle.CreateCategory(ctx, req)
}

// UpdateGiftCategory implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return handle.UpdateCategory(ctx, req)
}

// DeleteGiftCategory implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) DeleteGiftCategory(ctx context.Context, req *gift.GiftCategoryRequest) (resp bool, err error) {
	return handle.DeleteCategory(ctx, req)
}

// QueryGiftEffectPage implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftEffectPage(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectPageResponse, err error) {
	return handle.QueryEffectPage(ctx, req)
}

// QueryGiftEffectList implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftEffectList(ctx context.Context, req *gift.GiftEffectRequest) (resp []*gift.GiftEffectResponse, err error) {
	return handle.QueryEffectList(ctx, req)
}

// QueryGiftEffect implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectResponse, err error) {
	return handle.QueryEffect(ctx, req)
}

// CreateGiftEffect implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) CreateGiftEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return handle.CreateEffect(ctx, req)
}

// UpdateGiftEffect implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return handle.UpdateEffect(ctx, req)
}

// DeleteGiftEffect implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) DeleteGiftEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return handle.DeleteEffect(ctx, req)
}

// QueryGiftOrderPage implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftOrderPage(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderPageResponse, err error) {
	return handle.QueryOrderPage(ctx, req)
}

// QueryGiftOrderList implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftOrderList(ctx context.Context, req *gift.GiftOrderRequest) (resp []*gift.GiftOrderResponse, err error) {
	return handle.QueryOrderList(ctx, req)
}

// QueryGiftOrder implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp *gift.GiftOrderResponse, err error) {
	return handle.QueryOrder(ctx, req)
}

// CreateGiftOrder implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) CreateGiftOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return handle.CreateOrder(ctx, req)
}

// UpdateGiftOrder implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return handle.UpdateOrder(ctx, req)
}

// DeleteGiftOrder implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) DeleteGiftOrder(ctx context.Context, req *gift.GiftOrderRequest) (resp bool, err error) {
	return handle.DeleteOrder(ctx, req)
}

// QueryGiftStockPage implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftStockPage(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockPageResponse, err error) {
	return handle.QueryStockPage(ctx, req)
}

// QueryGiftStockList implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftStockList(ctx context.Context, req *gift.GiftStockRequest) (resp []*gift.GiftStockResponse, err error) {
	return handle.QueryStockList(ctx, req)
}

// QueryGiftStock implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) QueryGiftStock(ctx context.Context, req *gift.GiftStockRequest) (resp *gift.GiftStockResponse, err error) {
	return handle.QueryStock(ctx, req)
}

// CreateGiftStock implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) CreateGiftStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return handle.CreateStock(ctx, req)
}

// UpdateGiftStock implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) UpdateGiftStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return handle.UpdateStock(ctx, req)
}

// DeleteGiftStock implements the GiftServiceImpl interface.
func (s *GiftServiceImpl) DeleteGiftStock(ctx context.Context, req *gift.GiftStockRequest) (resp bool, err error) {
	return handle.DeleteStock(ctx, req)
}
