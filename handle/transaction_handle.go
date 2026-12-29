package handle

import (
	"context"

	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/service"
)

func QueryTransactionPage(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionPageResponse, err error) {
	return service.QueryTransactionPage(ctx, req)
}

func QueryTransactionList(ctx context.Context, req *payment.PaymentTransactionRequest) (resp []*payment.PaymentTransactionResponse, err error) {
	return service.QueryTransactionList(ctx, req)
}

func QueryTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionResponse, err error) {
	return service.QueryTransaction(ctx, req)
}

func CreateTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return service.CreateTransaction(ctx, req)
}

func UpdateTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return service.UpdateTransaction(ctx, req)
}

func DeleteTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return service.DeleteTransaction(ctx, req)
}
