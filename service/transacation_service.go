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

func QueryTransactionPage(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionPageResponse, err error) {
	list, total, err := repository.QueryTransactionPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentTransactionResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &payment.PaymentTransactionPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryTransactionList(ctx context.Context, req *payment.PaymentTransactionRequest) (resp []*payment.PaymentTransactionResponse, err error) {
	list, err := repository.QueryTransactionList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentTransactionResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionResponse, err error) {
	item, err := repository.QueryTransactionById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.PaymentTransaction{
		ID:            id,
		WalletId:      req.GetWalletId(),
		AssetId:       req.GetAssetId(),
		UserId:        req.GetUserId(),
		BizType:       req.GetBizType(),
		SourceNo:      req.GetSourceNo(),
		Direction:     req.Direction,
		Balance:       req.GetBalance(),
		BalanceBefore: req.GetBalanceBefore(),
		BalanceAfter:  req.GetBalanceAfter(),
		Remark:        req.GetRemark(),
		CreatedBy:     ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateTransaction(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryTransactionById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.WalletId = req.GetWalletId()
	item.AssetId = req.GetAssetId()
	item.UserId = req.GetUserId()
	item.BizType = req.GetBizType()
	item.SourceNo = req.GetSourceNo()
	item.Direction = req.Direction
	item.Balance = req.GetBalance()
	item.BalanceBefore = req.GetBalanceBefore()
	item.BalanceAfter = req.GetBalanceAfter()
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateTransaction(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	if err = repository.BatchDeleteTransaction(ctx, req.GetIdList()); err != nil {
		return false, err
	}
	return true, nil
}
