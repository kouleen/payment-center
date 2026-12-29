package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/payment"
)

type PaymentAsset struct {
	ID            int64      `json:"id,string" gorm:"column:id;primary_key;not null"`                                            // 主键ID
	WalletId      int64      `json:"walletId,string" gorm:"column:wallet_id;not null"`                                           // 钱包id
	UserId        int64      `json:"userId,string" gorm:"column:user_id;not null"`                                               // 用户ID
	AssetType     *int8      `json:"assetType" gorm:"column:asset_type;not null;default:1"`                                      // 资产类型
	Balance       int64      `json:"balance,string" gorm:"column:balance;not null;default:0"`                                    // 可用余额
	FrozenBalance int64      `json:"frozenBalance,string" gorm:"column:frozen_balance;not null;default:0"`                       // 冻结余额
	Version       int64      `json:"version" gorm:"column:version;not null;default:0"`                                           // 乐观锁版本
	Remark        string     `json:"remark" gorm:"column:remark;not null;default:''"`                                            // 备注
	IsDelete      *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`                                        // 删除标志
	CreatedBy     int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`                              // 创建人
	UpdatedBy     int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`                              // 修改人
	CreateTime    *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`                             // 创建时间
	UpdateTime    *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"` // 更新时间
}

func (p *PaymentAsset) TableName() string {
	return "payment_asset"
}

func (p *PaymentAsset) ConvertResp() *payment.PaymentAssetResponse {
	return &payment.PaymentAssetResponse{
		Id:            p.ID,
		WalletId:      p.WalletId,
		UserId:        p.UserId,
		AssetType:     p.AssetType,
		Balance:       p.Balance,
		FrozenBalance: p.FrozenBalance,
		Version:       p.Version,
		Remark:        p.Remark,
		IsDelete:      p.IsDelete,
		CreatedBy:     p.CreatedBy,
		UpdatedBy:     p.UpdatedBy,
		CreateTime:    p.CreateTime.UnixMilli(),
	}
}
