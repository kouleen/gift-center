package handle

import (
	"context"

	"github.com/kouleen/gift-center/service"
	"github.com/kouleen/idl/kitex_gen/gift"
)

func QueryEffectPage(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectPageResponse, err error) {
	return service.QueryEffectPage(ctx, req)
}

func QueryEffectList(ctx context.Context, req *gift.GiftEffectRequest) (resp []*gift.GiftEffectResponse, err error) {
	return service.QueryEffectList(ctx, req)
}

func QueryEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp *gift.GiftEffectResponse, err error) {
	return service.QueryEffect(ctx, req)
}

func CreateEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return service.CreateEffect(ctx, req)
}

func UpdateEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return service.UpdateEffect(ctx, req)
}

func DeleteEffect(ctx context.Context, req *gift.GiftEffectRequest) (resp bool, err error) {
	return service.DeleteEffect(ctx, req)
}
