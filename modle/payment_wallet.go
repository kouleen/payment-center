package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/payment"
)

type PaymentWallet struct {
	ID         int64      `json:"id,string" gorm:"column:id;primary_key;not null"`                                            // 主键ID
	UserId     int64      `json:"userId,string" gorm:"column:user_id;not null;uniqueIndex"`                                   // 用户ID
	Status     *int8      `json:"status" gorm:"column:status;not null;default:1"`                                             // 资产类型
	Remark     string     `json:"remark" gorm:"column:remark;not null;default:''"`                                            // 备注
	IsDelete   *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`                                        // 删除标志
	CreatedBy  int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`                              // 创建人
	UpdatedBy  int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`                              // 修改人
	CreateTime *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`                             // 创建时间
	UpdateTime *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"` // 更新时间
}

func (p *PaymentWallet) TableName() string {
	return "payment_wallet"
}

func (p *PaymentWallet) ConvertResp() *payment.PaymentWalletResponse {
	return &payment.PaymentWalletResponse{
		Id:         p.ID,
		UserId:     p.UserId,
		Status:     p.Status,
		Remark:     p.Remark,
		IsDelete:   p.IsDelete,
		CreatedBy:  p.CreatedBy,
		UpdatedBy:  p.UpdatedBy,
		CreateTime: p.CreateTime.UnixMilli(),
	}
}
