package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/modle"
	"github.com/kouleen/payment-center/utils"
	"gorm.io/gorm"
)

func QueryTransactionPage(ctx context.Context, req *payment.PaymentTransactionRequest) (resp []*modle.PaymentTransaction, total int64, err error) {
	query := getPaymentTransactionQuery(ctx, req)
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

func getPaymentTransactionQuery(ctx context.Context, req *payment.PaymentTransactionRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentTransaction{}).Where("is_delete = ?", 0)
	if req.WalletId != nil {
		query = query.Where("wallet_id = ?", req.WalletId)
	}
	if req.AssetId != nil {
		query = query.Where("asset_id = ?", req.AssetId)
	}
	if req.UserId != nil {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.GetBizType() != "" {
		query = query.Where("biz_type = ?", req.GetBizType())
	}
	if req.Direction != nil {
		query = query.Where("direction = ?", req.GetDirection())
	}
	if req.GetSourceNo() != "" {
		query = query.Where("source_no like ?", req.GetSourceNo()+"%")
	}
	return query
}

func QueryTransactionList(ctx context.Context, req *payment.PaymentTransactionRequest) (resp []*modle.PaymentTransaction, err error) {
	query := getPaymentTransactionQuery(ctx, req)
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

func QueryTransactionById(ctx context.Context, id int64) (resp *modle.PaymentTransaction, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentTransaction{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateTransaction(ctx context.Context, entity *modle.PaymentTransaction) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentTransaction{}).Create(entity).Error
}

func UpdateTransaction(ctx context.Context, entity *modle.PaymentTransaction) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentTransaction{}).Save(entity).Error
}

func BatchDeleteTransaction(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(idList) > 0 {
			return tx.Where("id in (?)", idList).Delete(&modle.PaymentTransaction{}).Error
		}
		return nil
	})
}
