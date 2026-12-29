package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/modle"
	"github.com/kouleen/payment-center/utils"
	"gorm.io/gorm"
)

func QueryWalletPage(ctx context.Context, req *payment.PaymentWalletRequest) (resp []*modle.PaymentWallet, total int64, err error) {
	query := getPaymentWalletQuery(ctx, req)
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

func getPaymentWalletQuery(ctx context.Context, req *payment.PaymentWalletRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentWallet{}).Where("is_delete = ?", 0)
	if len(req.GetIdList()) > 0 {
		query = query.Where("id IN (?)", req.GetIdList())
	}
	if len(req.GetUserIdList()) > 0 {
		query = query.Where("user_id IN (?)", req.GetUserIdList())
	}
	if req.UserId != nil {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.Status)
	}

	return query
}

func QueryWalletList(ctx context.Context, req *payment.PaymentWalletRequest) (resp []*modle.PaymentWallet, err error) {
	query := getPaymentWalletQuery(ctx, req)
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

func QueryWalletById(ctx context.Context, id int64) (resp *modle.PaymentWallet, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.PaymentWallet{}).Take(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateWallet(ctx context.Context, entity *modle.PaymentWallet) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentWallet{}).Create(entity).Error
}

func UpdateWallet(ctx context.Context, entity *modle.PaymentWallet) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Model(&modle.PaymentWallet{}).Where("id = ?", entity.ID).Save(entity).Error
}
