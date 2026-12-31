package main

import (
	"github.com/cloudwego/kitex/server"
	"github.com/kouleen/common/bootstrap"
	"github.com/kouleen/common/middleware"
	_ "github.com/kouleen/gift-center/message"
	"github.com/kouleen/idl/kitex_gen/gift/giftservice"
	"github.com/kouleen/idl/kitex_gen/rpc"
)

func main() {
	bootstrap.Run(rpc.GIFT_RPC_SERVER, func(option ...server.Option) server.Server {
		return giftservice.NewServer(new(GiftServiceImpl), option...)
	}, bootstrap.WithServerMiddleware(middleware.RpcServerMiddleware, middleware.TxServerMiddleware))
}
