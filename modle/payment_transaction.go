package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/payment"
)

type PaymentTransaction struct {
	ID            int64      `json:"id,string" gorm:"column:id;primary_key;not null"`                                            // 主键ID
	WalletId      int64      `json:"walletId,string" gorm:"column:wallet_id;not null"`                                           // 钱包id
	AssetId       int64      `json:"assetId,string" gorm:"column:asset_id;not null"`                                             // 资产ID
	UserId        int64      `json:"userId,string" gorm:"column:user_id;not null"`                                               // 用户ID
	BizType       string     `json:"bizType" gorm:"column:biz_type;not null;"`                                                   // 业务类型
	SourceNo      string     `json:"sourceNo" gorm:"column:source_no;not null;"`                                                 // 来源单号
	Direction     *int8      `json:"direction" gorm:"column:direction;not null;"`                                                // 交易方向 1 收入 2 支出
	Balance       int64      `json:"balance,string" gorm:"column:balance;not null;"`                                             // 变更余额
	BalanceBefore int64      `json:"balanceBefore,string" gorm:"column:balance_before;not null;default:0"`                       // 变更前余额
	BalanceAfter  int64      `json:"balanceAfter,string" gorm:"column:balance_after;not null;default:0"`                         // 变更后余额
	Remark        string     `json:"remark" gorm:"column:remark;not null;default:''"`                                            // 备注
	IsDelete      *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`                                        // 删除标志
	CreatedBy     int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`                              // 创建人
	UpdatedBy     int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`                              // 修改人
	CreateTime    *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`                             // 创建时间
	UpdateTime    *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"` // 更新时间
}

func (p *PaymentTransaction) TableName() string {
	return "payment_transaction"
}

func (p *PaymentTransaction) ConvertResp() *payment.PaymentTransactionResponse {
	return &payment.PaymentTransactionResponse{
		Id:            p.ID,
		WalletId:      p.WalletId,
		AssetId:       p.AssetId,
		UserId:        p.UserId,
		BizType:       p.BizType,
		SourceNo:      p.SourceNo,
		Direction:     p.Direction,
		Balance:       p.Balance,
		BalanceBefore: p.BalanceBefore,
		BalanceAfter:  p.BalanceAfter,
		Remark:        p.Remark,
		IsDelete:      p.IsDelete,
		CreatedBy:     p.CreatedBy,
		UpdatedBy:     p.UpdatedBy,
		CreateTime:    p.CreateTime.UnixMilli(),
	}
}
