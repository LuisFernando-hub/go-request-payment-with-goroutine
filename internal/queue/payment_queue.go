package queue

import "github.com/LuisFernando-hub/go-payment-gateway-requests/internal/models"


var PaymentQueue = make(chan models.Payment, 1000)