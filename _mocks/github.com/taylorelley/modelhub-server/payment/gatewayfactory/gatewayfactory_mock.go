package gatewayfactory

import (
	"github.com/stretchr/testify/mock"
	"github.com/taylorelley/modelhub-server/common/utils/payment/consts"
	"github.com/taylorelley/modelhub-server/payment/gateway"
)

type MockPaymentGatewayFactory struct {
	mock.Mock
}

func (m *MockPaymentGatewayFactory) GetPaymentGateway(paymentChannel consts.PaymentChannel) (gateway.PaymentGateway, error) {
	args := m.Called(paymentChannel)
	return args.Get(0).(gateway.PaymentGateway), args.Error(1)
}
