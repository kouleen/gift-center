package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/gift"
)

type GiftCategory struct {
	ID           int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	CategoryName string     `json:"categoryName" gorm:"column:category_name;not null"`
	ParentId     int64      `json:"parentId,string" gorm:"column:parent_id;not null;default:0"`
	Sort         *int32     `json:"sort" gorm:"column:sort;not null;default:0"`
	Status       *int8      `json:"status" gorm:"column:status;not null;default:0"`
	Remark       string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete     *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy    int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy    int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime   *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime   *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (p *GiftCategory) TableName() string {
	return "gift_category"
}

func (p *GiftCategory) ConvertResp() *gift.GiftCategoryResponse {
	return &gift.GiftCategoryResponse{
		Id:           p.ID,
		CategoryName: p.CategoryName,
		ParentId:     p.ParentId,
		Sort:         p.Sort,
		Status:       p.Status,
		Remark:       p.Remark,
		IsDelete:     p.IsDelete,
		CreatedBy:    p.CreatedBy,
		UpdatedBy:    p.UpdatedBy,
		CreateTime:   p.CreateTime.UnixMilli(),
	}
}
