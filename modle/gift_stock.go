package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/gift"
)

type GiftStock struct {
	ID          int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	GiftId      int64      `json:"giftId,string" gorm:"column:gift_id;not null"`              // 礼物id
	Unlimited   *int8      `json:"unlimited" gorm:"column:unlimited;not null;"`               // 是否不限量：0否 1是
	TotalStock  int64      `json:"totalStock" gorm:"column:total_stock;not null;default:0"`   // 总库存
	RemainStock int64      `json:"remainStock" gorm:"column:remain_stock;not null;default:0"` // 剩余库存
	Remark      string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete    *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy   int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy   int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime  *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime  *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GiftStock) TableName() string {
	return "gift_stock"
}

func (p *GiftStock) ConvertResp() *gift.GiftStockResponse {
	return &gift.GiftStockResponse{
		Id:          p.ID,
		GiftId:      p.GiftId,
		Unlimited:   p.Unlimited,
		TotalStock:  p.TotalStock,
		RemainStock: p.RemainStock,
		Remark:      p.Remark,
		IsDelete:    p.IsDelete,
		CreatedBy:   p.CreatedBy,
		UpdatedBy:   p.UpdatedBy,
		CreateTime:  p.CreateTime.UnixMilli(),
	}
}
