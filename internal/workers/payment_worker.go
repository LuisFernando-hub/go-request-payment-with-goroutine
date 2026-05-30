package workers

import (
	"log"
	"time"

	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/models"
	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/services"
)


func StartWorker(id int, jobs <-chan models.Payment) {
	for payment := range jobs {
		log.Printf("[Worker %d] Processando pagamento %s", id, payment.ID)
		
		//Simula processamento pessado
		time.Sleep(2 * time.Second)

		storedPayment := services.Payments[payment.ID]

		storedPayment.Status = "paid"

		services.Payments[payment.ID] = storedPayment

		log.Printf("[Worker %d] Pagamento %s aprovado", id, payment.ID)
	}
}