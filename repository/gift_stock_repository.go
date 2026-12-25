package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/utils"
	"github.com/kouleen/idl/kitex_gen/gift"
	"gorm.io/gorm"
)

func QueryStockPage(ctx context.Context, req *gift.GiftStockRequest) (resp []*modle.GiftStock, total int64, err error) {
	query := getGiftStockQuery(ctx, req)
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

func getGiftStockQuery(ctx context.Context, req *gift.GiftStockRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftStock{}).Where("is_delete = ?", 0)
	if req.GiftId != nil {
		query = query.Where("gift_id = ?", req.GetGiftId())
	}
	if req.Unlimited != nil {
		query = query.Where("unlimited = ?", req.GetUnlimited())
	}
	if req.GetRemark() != "" {
		query = query.Where("remark like ?", "%"+req.GetRemark()+"%")
	}
	return query
}

func QueryStockList(ctx context.Context, req *gift.GiftStockRequest) (resp []*modle.GiftStock, err error) {
	query := getGiftStockQuery(ctx, req)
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

func QueryStockById(ctx context.Context, id int64) (resp *modle.GiftStock, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftStock{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateStock(ctx context.Context, entity *modle.GiftStock) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.GiftStock{}).Create(entity).Error
}

func UpdateStock(ctx context.Context, entity *modle.GiftStock) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.GiftStock{}).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchDeleteStock(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GiftStock{}).Error; err != nil {
			return err
		}
		return nil
	})
}
