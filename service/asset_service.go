package service

import (
	"context"
	"errors"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/kouleen/common/pkg/ctxutil"
	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/modle"
	"github.com/kouleen/payment-center/repository"
	"gorm.io/gorm"
)

func QueryAssetPage(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetPageResponse, err error) {
	list, total, err := repository.QueryAssetPage(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentAssetResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return &payment.PaymentAssetPageResponse{
		Total:   total,
		Records: respList,
	}, err
}

func QueryAssetList(ctx context.Context, req *payment.PaymentAssetRequest) (resp []*payment.PaymentAssetResponse, err error) {
	list, err := repository.QueryAssetList(ctx, req)
	if err != nil {
		return
	}
	respList := make([]*payment.PaymentAssetResponse, len(list))
	for index, item := range list {
		respList[index] = item.ConvertResp()
	}
	return respList, nil
}

func QueryAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetResponse, err error) {
	item, err := repository.QueryAssetById(ctx, req.GetId())
	if err != nil {
		return
	}
	return item.ConvertResp(), err
}

func CreateAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	item, err := repository.QueryAssetByUserId(ctx, req.GetUserId(), req.GetAssetType())
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	if item != nil {
		return false, errors.New("user asset already exists")
	}
	node, err := snowflake.NewNode(1)
	if err != nil {
		return false, err
	}
	id := node.Generate().Int64()
	entity := &modle.PaymentAsset{
		ID:            id,
		WalletId:      req.GetWalletId(),
		UserId:        req.GetUserId(),
		AssetType:     req.AssetType,
		Balance:       req.GetBalance(),
		FrozenBalance: req.GetFrozenBalance(),
		Version:       req.GetVersion(),
		Remark:        req.GetRemark(),
		CreatedBy:     ctxutil.GetUserId(ctx),
	}
	if err = repository.CreateAsset(ctx, entity); err != nil {
		return false, err
	}
	return true, nil
}

func UpdateAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	now := time.Now()
	item, err := repository.QueryAssetById(ctx, req.GetId())
	if err != nil {
		return
	}
	item.WalletId = req.GetWalletId()
	item.UserId = req.GetUserId()
	item.AssetType = req.AssetType
	item.Balance = req.GetBalance()
	item.FrozenBalance = req.GetFrozenBalance()
	item.Remark = req.GetRemark()
	item.UpdatedBy = ctxutil.GetUserId(ctx)
	item.UpdateTime = &now
	if err = repository.UpdateAsset(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

func DeleteAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	itemList, err := repository.QueryAssetByIdList(ctx, req.GetIdList())
	if err != nil {
		return
	}
	isDelete := int8(1)
	now := time.Now()
	for _, item := range itemList {
		item.IsDelete = &isDelete
		item.UpdatedBy = ctxutil.GetUserId(ctx)
		item.UpdateTime = &now
	}
	if err = repository.BatchUpdateAsset(ctx, itemList); err != nil {
		return false, err
	}
	return true, nil
}
