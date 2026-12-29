package service

import (
	"context"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/modle"
	"github.com/kouleen/payment-center/repository"
)

func QueryWalletPage(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletPageResponse, err error) {
	list, total, err := repository.QueryWalletPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentWalletResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &payment.PaymentWalletPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryWalletList(ctx context.Context, req *payment.PaymentWalletRequest) (resp []*payment.PaymentWalletResponse, err error) {
	list, err := repository.QueryWalletList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentWalletResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletResponse, err error) {
	item, err := repository.QueryWalletById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.PaymentWallet{
		ID:        id,
		UserId:    req.GetId(),
		Status:    req.Status,
		Remark:    req.GetRemark(),
		CreatedBy: ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateWallet(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryWalletById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.UserId = req.GetUserId()
	item.Status = req.Status
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateWallet(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryWalletById(ctx, req.GetId())
	if err != nil {
		return
	}
	isDelete := int8(1)
	item.IsDelete = &isDelete
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateWallet(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}
