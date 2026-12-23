package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/gift"
)

type GiftOrder struct {
	ID         int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	OrderNo    string     `json:"orderNo" gorm:"column:order_no;not null"`                 // 订单号
	GiftId     int64      `json:"giftId,string" gorm:"column:gift_id;not null"`            // 礼物id
	GiftName   string     `json:"giftName" gorm:"column:gift_name;not null;"`              // 礼物名称快照
	GiftPrice  int64      `json:"giftPrice" gorm:"column:gift_price;not null;default:0"`   // 单价快照
	SenderId   int64      `json:"senderId,string" gorm:"column:sender_id;not null"`        // 送礼人id
	ReceiverId int64      `json:"receiverId,string" gorm:"column:receiver_id;not null"`    // 收礼人id
	RoomId     int64      `json:"roomId,string" gorm:"column:room_id;not null;default:0"`  // 房间id
	Quantity   *int32     `json:"quantity" gorm:"column:quantity;not null;default:1"`      // 礼物数量
	TotalPrice int64      `json:"totalPrice" gorm:"column:total_price;not null;default:0"` // 订单总金额
	Remark     string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete   *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy  int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy  int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GiftOrder) TableName() string {
	return "gift_order"
}

func (p *GiftOrder) ConvertResp() *gift.GiftOrderResponse {
	return &gift.GiftOrderResponse{
		Id:         p.ID,
		OrderNo:    p.OrderNo,
		GiftId:     p.GiftId,
		GiftName:   p.GiftName,
		GiftPrice:  p.GiftPrice,
		SenderId:   p.SenderId,
		ReceiverId: p.ReceiverId,
		RoomId:     p.RoomId,
		Quantity:   p.Quantity,
		TotalPrice: p.TotalPrice,
		Remark:     p.Remark,
		IsDelete:   p.IsDelete,
		CreatedBy:  p.CreatedBy,
		UpdatedBy:  p.UpdatedBy,
		CreateTime: p.CreateTime.UnixMilli(),
	}
}
