package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/gift"
)

type GiftEffect struct {
	ID           int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	GiftId       int64      `json:"giftId,string" gorm:"column:gift_id;not null"`                // 礼物id
	EffectType   *int8      `json:"effectType" gorm:"column:effect_type;not null;default:1"`     // 1小特效 2全屏 3连击 4暴击
	EffectUrl    string     `json:"effectUrl" gorm:"column:effect_url;not null;default:''"`      // 特效资源url
	Duration     *int32     `json:"duration" gorm:"column:duration;not null;default:0"`          // 动画时长，毫秒
	ComboEnabled *int8      `json:"comboEnabled" gorm:"column:combo_enabled;not null;default:0"` // 是否支持连击
	ComboMax     *int32     `json:"comboMax" gorm:"column:combo_max;not null;default:0"`         // 最大连击数，0不限
	Priority     *int32     `json:"priority" gorm:"column:priority;not null;default:0"`          // 特效优先级
	Status       *int8      `json:"status" gorm:"column:status;not null;default:0"`
	Remark       string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete     *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy    int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy    int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime   *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime   *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GiftEffect) TableName() string {
	return "gift_effect"
}

func (p *GiftEffect) ConvertResp() *gift.GiftEffectResponse {
	return &gift.GiftEffectResponse{
		Id:           p.ID,
		GiftId:       p.GiftId,
		EffectType:   p.EffectType,
		EffectUrl:    p.EffectUrl,
		Duration:     p.Duration,
		ComboEnabled: p.ComboEnabled,
		ComboMax:     p.ComboMax,
		Priority:     p.Priority,
		Status:       p.Status,
		Remark:       p.Remark,
		IsDelete:     p.IsDelete,
		CreatedBy:    p.CreatedBy,
		UpdatedBy:    p.UpdatedBy,
		CreateTime:   p.CreateTime.UnixMilli(),
	}
}
