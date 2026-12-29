package handle

import (
	"context"

	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/service"
)

func QueryWalletPage(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletPageResponse, err error) {
	return service.QueryWalletPage(ctx, req)
}

func QueryWalletList(ctx context.Context, req *payment.PaymentWalletRequest) (resp []*payment.PaymentWalletResponse, err error) {
	return service.QueryWalletList(ctx, req)
}

func QueryWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletResponse, err error) {
	return service.QueryWallet(ctx, req)
}

func CreateWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return service.CreateWallet(ctx, req)
}

func UpdateWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return service.UpdateWallet(ctx, req)
}

func DeleteWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return service.DeleteWallet(ctx, req)
}
