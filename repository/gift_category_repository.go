package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/utils"
	"github.com/kouleen/idl/kitex_gen/gift"
	"gorm.io/gorm"
)

func QueryCategoryPage(ctx context.Context, req *gift.GiftCategoryRequest) (resp []*modle.GiftCategory, total int64, err error) {
	query := getGiftCategoryQuery(ctx, req)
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
	query = query.Order("create_time desc,id desc,sort")
	i := (req.GetCurrent() - 1) * req.GetSize()
	if err = query.Offset(int(i)).Limit(int(req.GetSize())).Find(&resp).Error; err != nil {
		return
	}
	return
}

func getGiftCategoryQuery(ctx context.Context, req *gift.GiftCategoryRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftCategory{}).Where("is_delete = ?", 0)
	if len(req.GetIdList()) > 0 {
		query = query.Where("id in (?)", req.GetIdList())
	}
	if req.ParentId != nil {
		query = query.Where("parent_id = ?", req.ParentId)
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.Status)
	}
	if req.GetCategoryName() != "" {
		query = query.Where("category_name like ?", "%"+req.GetCategoryName()+"%")
	}
	return query
}

func QueryCategoryList(ctx context.Context, req *gift.GiftCategoryRequest) (resp []*modle.GiftCategory, err error) {
	query := getGiftCategoryQuery(ctx, req)
	if req.Params != nil {
		if req.GetParams().GetBeginTime() != "" && req.GetParams().GetEndTime() != "" {
			startUTC, endUTC, err := utils.DateToLocalRange(req.GetParams().GetBeginTime(), req.GetParams().GetEndTime())
			if err != nil {
				return nil, err
			}
			query = query.Where("create_time between ? and ?", startUTC, endUTC)
		}
	}
	query = query.Order("create_time desc,sort")
	if err = query.Find(&resp).Error; err != nil {
		return
	}
	return
}

func QueryCategoryById(ctx context.Context, id int64) (resp *modle.GiftCategory, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftCategory{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateCategory(ctx context.Context, entity *modle.GiftCategory) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Create(entity).Error
}

func UpdateCategory(ctx context.Context, entity *modle.GiftCategory) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchDeleteCategory(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GiftCategory{}).Error; err != nil {
			return err
		}
		return nil
	})
}
