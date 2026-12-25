package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/utils"
	"github.com/kouleen/idl/kitex_gen/gift"
	"gorm.io/gorm"
)

func QueryOrderPage(ctx context.Context, req *gift.GiftOrderRequest) (resp []*modle.GiftOrder, total int64, err error) {
	query := getGiftOrderQuery(ctx, req)
	if req.Params != nil {
		if req.GetParams().GetBeginTime() != "" && req.GetParams().GetEndTime() != "" {
			startUTC, endUTC, err := utils.DateToLocalRange(req.GetParams().GetBeginTime(), req.GetParams().GetEndTime())
			if err != nil {
				return nil, 0, err
			}
			query = query.Where("create_time between ? and ?", startUTC, endUTC)
		}
	}
	if err = query.Count(&total).Error; err != nil || total == 0 {
		return
	}
	query = query.Order("create_time desc,id desc")
	i := (req.GetCurrent() - 1) * req.GetSize()
	if err = query.Offset(int(i)).Limit(int(req.GetSize())).Find(&resp).Error; err != nil {
		return
	}
	return
}

func getGiftOrderQuery(ctx context.Context, req *gift.GiftOrderRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftOrder{}).Where("is_delete = ?", 0)
	if req.GiftId != nil {
		query = query.Where("gift_id = ?", req.GetGiftId())
	}
	if req.SenderId != nil {
		query = query.Where("sender_id = ?", req.GetSenderId())
	}
	if req.ReceiverId != nil {
		query = query.Where("receiver_id = ?", req.GetReceiverId())
	}
	if req.RoomId != nil {
		query = query.Where("room_id = ?", req.GetRoomId())
	}
	if req.GetOrderNo() != "" {
		query = query.Where("order_no like ?", req.GetOrderNo()+"%")
	}
	if req.GetGiftName() != "" {
		query = query.Where("gift_name like ?", "%"+req.GetGiftName()+"%")
	}
	return query
}

func QueryOrderList(ctx context.Context, req *gift.GiftOrderRequest) (resp []*modle.GiftOrder, err error) {
	query := getGiftOrderQuery(ctx, req)
	if req.Params != nil {
		if req.GetParams().GetBeginTime() != "" && req.GetParams().GetEndTime() != "" {
			startUTC, endUTC, err := utils.DateToLocalRange(req.GetParams().GetBeginTime(), req.GetParams().GetEndTime())
			if err != nil {
				return nil, err
			}
			query = query.Where("create_time between ? and ?", startUTC, endUTC)
		}
	}
	query = query.Order("create_time desc")
	if err = query.Find(&resp).Error; err != nil {
		return
	}
	return
}

func QueryOrderById(ctx context.Context, id int64) (resp *modle.GiftOrder, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftOrder{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateOrder(ctx context.Context, entity *modle.GiftOrder) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.GiftOrder{}).Create(entity).Error
}

func UpdateOrder(ctx context.Context, entity *modle.GiftOrder) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.GiftOrder{}).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchDeleteOrder(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GiftOrder{}).Error; err != nil {
			return err
		}
		return nil
	})
}
