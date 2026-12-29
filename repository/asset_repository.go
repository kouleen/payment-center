package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/modle"
	"github.com/kouleen/payment-center/utils"
	"gorm.io/gorm"
)

func QueryAssetPage(ctx context.Context, req *payment.PaymentAssetRequest) (resp []*modle.PaymentAsset, total int64, err error) {
	query := getPaymentAssetQuery(ctx, req)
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

func getPaymentAssetQuery(ctx context.Context, req *payment.PaymentAssetRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Where("is_delete = ?", 0)
	if req.WalletId != nil {
		query = query.Where("wallet_id = ?", req.WalletId)
	}
	if req.UserId != nil {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.AssetType != nil {
		query = query.Where("asset_type = ?", req.AssetType)
	}
	return query
}

func QueryAssetList(ctx context.Context, req *payment.PaymentAssetRequest) (resp []*modle.PaymentAsset, err error) {
	query := getPaymentAssetQuery(ctx, req)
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

func QueryAssetById(ctx context.Context, id int64) (resp *modle.PaymentAsset, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func QueryAssetByIdList(ctx context.Context, idList []int64) (resp []*modle.PaymentAsset, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Where("is_delete = 0 and id in (?)", idList).Find(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func QueryAssetByUserId(ctx context.Context, userId int64, assetType int8) (resp *modle.PaymentAsset, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Where("is_delete = ?", 0).Where("user_id = ? and asset_type = ?", userId, assetType).Take(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func CreateAsset(ctx context.Context, entity *modle.PaymentAsset) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Create(entity).Error
}

func UpdateAsset(ctx context.Context, entity *modle.PaymentAsset) (err error) {
	result := mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).
		Where("id = ? and version = ?", entity.ID, entity.Version).Updates(map[string]any{
		"wallet_id":      entity.WalletId,
		"user_id":        entity.UserId,
		"asset_type":     entity.AssetType,
		"balance":        entity.Balance,
		"frozen_balance": entity.FrozenBalance,
		"version":        gorm.Expr("version + 1"),
		"remark":         entity.Remark,
		"updated_by":     entity.UpdatedBy,
		"update_time":    entity.UpdateTime,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func BatchUpdateAsset(ctx context.Context, entityList []*modle.PaymentAsset) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentAsset{}).Transaction(func(tx *gorm.DB) error {
		if len(entityList) > 0 {
			for _, item := range entityList {
				if txErr := tx.Where("id = ? and version = ?", item.ID, item.Version).Updates(map[string]any{
					"version":     gorm.Expr("version + 1"),
					"updated_by":  item.UpdatedBy,
					"update_time": item.UpdateTime,
				}).Error; txErr != nil {
					return txErr
				}
			}
		}
		return nil
	})
}
