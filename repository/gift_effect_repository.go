package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/utils"
	"github.com/kouleen/idl/kitex_gen/gift"
	"gorm.io/gorm"
)

func QueryEffectPage(ctx context.Context, req *gift.GiftEffectRequest) (resp []*modle.GiftEffect, total int64, err error) {
	query := getGiftEffectQuery(ctx, req)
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

func getGiftEffectQuery(ctx context.Context, req *gift.GiftEffectRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftEffect{}).Where("is_delete = ?", 0)
	if req.GiftId != nil {
		query = query.Where("gift_id = ?", req.GetGiftId())
	}
	if req.EffectType != nil {
		query = query.Where("effect_type = ?", req.GetEffectType())
	}
	if req.ComboEnabled != nil {
		query = query.Where("combo_enabled = ?", req.GetComboEnabled())
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.GetStatus())
	}
	return query
}

func QueryEffectList(ctx context.Context, req *gift.GiftEffectRequest) (resp []*modle.GiftEffect, err error) {
	query := getGiftEffectQuery(ctx, req)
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

func QueryEffectById(ctx context.Context, id int64) (resp *modle.GiftEffect, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftEffect{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateEffect(ctx context.Context, entity *modle.GiftEffect) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(entity).Create(entity).Error
}

func UpdateEffect(ctx context.Context, entity *modle.GiftEffect) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Model(entity).Save(entity).Error
}

func BatchDeleteEffect(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GiftEffect{}).Error; err != nil {
			return err
		}
		return nil
	})
}
