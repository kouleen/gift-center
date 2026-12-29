package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/gift-center/modle"
	"github.com/kouleen/gift-center/utils"
	"github.com/kouleen/idl/kitex_gen/gift"
	"gorm.io/gorm"
)

func QueryHeaderPage(ctx context.Context, req *gift.GiftHeaderRequest) (resp []*modle.GiftHeader, total int64, err error) {
	query := getGiftHeaderQuery(ctx, req)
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

func getGiftHeaderQuery(ctx context.Context, req *gift.GiftHeaderRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftHeader{}).Where("is_delete = ?", 0)
	if len(req.GetIdList()) > 0 {
		query = query.Where("id in (?)", req.GetIdList())
	}
	if req.CategoryId != nil {
		query = query.Where("category_id = ?", req.GetCategoryId())
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.GetStatus())
	}
	if req.WorkflowStatus != nil {
		query = query.Where("workflow_status = ?", req.GetWorkflowStatus())
	}
	if req.GetFlowNo() != "" {
		query = query.Where("flow_no like ?", req.GetFlowNo()+"%")
	}
	if req.GiftName != "" {
		query = query.Where("gift_name like ?", "%"+req.GetGiftName()+"%")
	}
	return query
}

func QueryHeaderList(ctx context.Context, req *gift.GiftHeaderRequest) (resp []*modle.GiftHeader, err error) {
	query := getGiftHeaderQuery(ctx, req)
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

func QueryHeaderById(ctx context.Context, id int64) (resp *modle.GiftHeader, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftHeader{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func QueryHeaderByIdList(ctx context.Context, idList []int64) (resp []*modle.GiftHeader, err error) {
	if len(idList) == 0 {
		return
	}
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftHeader{}).Where("id in (?)", idList).Find(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func QueryHeaderByFlowNo(ctx context.Context, flowNo string) (resp *modle.GiftHeader, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GiftHeader{}).Where("flow_no = ?", flowNo).Take(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func CreateHeader(ctx context.Context, entity *modle.GiftHeader) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.GiftHeader{}).Create(entity).Error
}

func UpdateHeader(ctx context.Context, entity *modle.GiftHeader) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Model(&modle.GiftHeader{}).Save(entity).Error
}

func BatchDeleteHeader(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GiftHeader{}).Error; err != nil {
			return err
		}
		return nil
	})
}
