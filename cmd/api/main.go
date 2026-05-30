package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	dtos "github.com/LuisFernando-hub/go-payment-gateway-requests/internal/Dtos"
	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/models"
	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/queue"
	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/services"
	"github.com/LuisFernando-hub/go-payment-gateway-requests/internal/workers"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("API Online"))
	});

	for i := 1; i <= 5; i++ {
		go workers.StartWorker(i, queue.PaymentQueue)
	}

	//Cria o payment
	http.HandleFunc("/payment", createPayment)

	//Busca Payment
	http.HandleFunc("/payment/get", getPayment)

	log.Println("Servidor iniciado na porta 8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatal(err)
	}

}

func createPayment(w http.ResponseWriter, r *http.Request) {
	var payment models.Payment

	err := json.NewDecoder(r.Body).Decode(&payment)

	if err != nil {
		http.Error(w, "JSON invalido", 400)
	}

	payment.Status = "processing"

	queue.PaymentQueue <- payment

	response := dtos.ApiResponse[models.PaymentResponse]{
		Success: true,
		Data: models.PaymentResponse{
			Customer: payment.Customer,
			Amount: payment.Amount,
			Status: payment.Status,
		},
	}

	//Salva o payment em memoria
	services.Payments[payment.ID] = payment

	fmt.Println("Response:", response)

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func getPayment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	payment, exists := services.Payments[id]

	if !exists {
		http.Error(w, "Não encontrado", 404)
		return
	}

	json.NewEncoder(w).Encode(payment)
}
