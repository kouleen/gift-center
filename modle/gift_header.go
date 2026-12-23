package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/gift"
)

const (
	PREPARE  int8 = iota // 待提交
	REVIEW               // 审批中
	APPROVED             // 已审批
	REJECTED             // 被驳回
	CLOSED               // 已关闭
)

type GiftHeader struct {
	ID             int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	GiftName       string     `json:"giftName" gorm:"column:guild_name;not null"`
	CategoryId     int64      `json:"categoryId,string" gorm:"column:category_id;not null;default:0"`
	GiftIcon       string     `json:"giftIcon" gorm:"column:gift_icon;not null;default:''"`
	GiftImage      string     `json:"giftImage" gorm:"column:gift_image;not null;default:''"`
	Price          int64      `json:"price" gorm:"column:price;not null;default:0;type:bigint unsigned"`
	Sort           *int32     `json:"sort" gorm:"column:sort;not null;default:0"`
	WorkflowStatus *int8      `json:"workflowStatus" gorm:"column:workflow_status;not null;default:0"`
	FlowNo         string     `json:"flowNo" gorm:"column:flow_no;default:''"`
	Status         *int8      `json:"status" gorm:"column:status;not null;default:0"`
	Remark         string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete       *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy      int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy      int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime     *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime     *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GiftHeader) TableName() string {
	return "gift_header"
}

func (p *GiftHeader) ConvertResp() *gift.GiftHeaderResponse {
	return &gift.GiftHeaderResponse{
		Id:             p.ID,
		GiftName:       p.GiftName,
		CategoryId:     p.CategoryId,
		GiftIcon:       p.GiftIcon,
		GiftImage:      p.GiftImage,
		Price:          p.Price,
		Sort:           p.Sort,
		WorkflowStatus: p.WorkflowStatus,
		FlowNo:         p.FlowNo,
		Status:         p.Status,
		Remark:         p.Remark,
		IsDelete:       p.IsDelete,
		CreatedBy:      p.CreatedBy,
		UpdatedBy:      p.UpdatedBy,
		CreateTime:     p.CreateTime.UnixMilli(),
	}
}
