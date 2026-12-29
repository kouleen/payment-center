package main

import (
	"context"

	"github.com/kouleen/idl/kitex_gen/payment"
	"github.com/kouleen/payment-center/handle"
)

// PaymentServiceImpl implements the last service interface defined in the IDL.
type PaymentServiceImpl struct{}

// QueryPaymentRechargePage implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentRechargePage(ctx context.Context, req *payment.PaymentRechargeRequest) (resp *payment.PaymentRechargePageResponse, err error) {
	return handle.QueryRechargePage(ctx, req)
}

// QueryPaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp *payment.PaymentRechargeResponse, err error) {
	return handle.QueryRecharge(ctx, req)
}

// SyncPaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) SyncPaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp *payment.PaymentRechargeResponse, err error) {
	return
}

// CreatePaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) CreatePaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp bool, err error) {
	return
}

// UpdatePaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) UpdatePaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp bool, err error) {
	return
}

// CommitPaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) CommitPaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp bool, err error) {
	return
}

// ClosePaymentRecharge implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) ClosePaymentRecharge(ctx context.Context, req *payment.PaymentRechargeRequest) (resp bool, err error) {
	return
}

// QueryPaymentWalletPage implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentWalletPage(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletPageResponse, err error) {
	return handle.QueryWalletPage(ctx, req)
}

// QueryPaymentWalletList implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentWalletList(ctx context.Context, req *payment.PaymentWalletRequest) (resp []*payment.PaymentWalletResponse, err error) {
	return handle.QueryWalletList(ctx, req)
}

// QueryPaymentWallet implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp *payment.PaymentWalletResponse, err error) {
	return handle.QueryWallet(ctx, req)
}

// CreatePaymentWallet implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) CreatePaymentWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return handle.CreateWallet(ctx, req)
}

// UpdatePaymentWallet implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) UpdatePaymentWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return handle.UpdateWallet(ctx, req)
}

// DeletePaymentWallet implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) DeletePaymentWallet(ctx context.Context, req *payment.PaymentWalletRequest) (resp bool, err error) {
	return handle.DeleteWallet(ctx, req)
}

// QueryPaymentAssetPage implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentAssetPage(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetPageResponse, err error) {
	return handle.QueryAssetPage(ctx, req)
}

// QueryPaymentAssetList implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentAssetList(ctx context.Context, req *payment.PaymentAssetRequest) (resp []*payment.PaymentAssetResponse, err error) {
	return handle.QueryAssetList(ctx, req)
}

// QueryPaymentAsset implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp *payment.PaymentAssetResponse, err error) {
	return handle.QueryAsset(ctx, req)
}

// CreatePaymentAsset implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) CreatePaymentAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return handle.CreateAsset(ctx, req)
}

// UpdatePaymentAsset implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) UpdatePaymentAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return handle.UpdateAsset(ctx, req)
}

// DeletePaymentAsset implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) DeletePaymentAsset(ctx context.Context, req *payment.PaymentAssetRequest) (resp bool, err error) {
	return handle.DeleteAsset(ctx, req)
}

// QueryPaymentTransactionPage implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentTransactionPage(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionPageResponse, err error) {
	return handle.QueryTransactionPage(ctx, req)
}

// QueryPaymentTransactionList implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentTransactionList(ctx context.Context, req *payment.PaymentTransactionRequest) (resp []*payment.PaymentTransactionResponse, err error) {
	return handle.QueryTransactionList(ctx, req)
}

// QueryPaymentTransaction implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) QueryPaymentTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp *payment.PaymentTransactionResponse, err error) {
	return handle.QueryTransaction(ctx, req)
}

// CreatePaymentTransaction implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) CreatePaymentTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return handle.CreateTransaction(ctx, req)
}

// UpdatePaymentTransaction implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) UpdatePaymentTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return handle.UpdateTransaction(ctx, req)
}

// DeletePaymentTransaction implements the PaymentServiceImpl interface.
func (s *PaymentServiceImpl) DeletePaymentTransaction(ctx context.Context, req *payment.PaymentTransactionRequest) (resp bool, err error) {
	return handle.DeleteTransaction(ctx, req)
}
