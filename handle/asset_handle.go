package handle

import (
	"context"

	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/service"
)

func QueryAssetPage(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetPageResponse, err error) {
	return service.QueryAssetPage(ctx, req)
}

func QueryAssetList(ctx context.Context, req *payment.PaymentAssetRequest) (resp []*payment.PaymentAssetResponse, err error) {
	return service.QueryAssetList(ctx, req)
}

func QueryAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetResponse, err error) {
	return service.QueryAsset(ctx, req)
}

func CreateAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return service.CreateAsset(ctx, req)
}

func UpdateAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return service.UpdateAsset(ctx, req)
}

func DeleteAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return service.DeleteAsset(ctx, req)
}
