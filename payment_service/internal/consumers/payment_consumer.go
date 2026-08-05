package consumers

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"payment_service/internal/rabbitmq"
	"payment_service/internal/services"
	"payment_service/shared/events"
)

type PaymentConsumer struct {
	RabbitMQ       *rabbitmq.Client
	PaymentService *services.PaymentService
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
}

func NewPaymentConsumer(rmq *rabbitmq.Client, paymentService *services.PaymentService) *PaymentConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	return &PaymentConsumer{
		RabbitMQ:       rmq,
		PaymentService: paymentService,
		ctx:            ctx,
		cancel:         cancel,
	}
}

func (c *PaymentConsumer) Start() {
	go c.consumeOrderEvents()
	log.Println("📨 Payment event consumers started")
}

func (c *PaymentConsumer) Stop() {
	c.cancel()
	c.wg.Wait()
	log.Println("📨 Payment event consumers stopped")
}

func (c *PaymentConsumer) consumeOrderEvents() {
	c.wg.Add(1)
	defer c.wg.Done()

	messages, err := c.RabbitMQ.Consume("order_events", "order.created", "payment_order_queue")
	if err != nil {
		log.Printf("❌ Failed to consume order events: %v", err)
		return
	}

	for {
		select {
		case <-c.ctx.Done():
			return
		case msg := <-messages:
			c.handleOrderEvent(msg.Body)
		}
	}
}

func (c *PaymentConsumer) handleOrderEvent(body []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("❌ Failed to unmarshal order event: %v", err)
		return
	}

	eventType, _ := event["type"].(string)

	if eventType != events.OrderCreated {
		return
	}

	var orderEvent events.OrderCreatedEvent
	if err := json.Unmarshal(body, &orderEvent); err != nil {
		log.Printf("❌ Failed to unmarshal order.created: %v", err)
		return
	}

	log.Printf("📨 Received order.created event for order: %d", orderEvent.OrderID)

	// Auto-create payment for the order
	payment, err := c.PaymentService.CreatePayment(
		orderEvent.UserID,
		orderEvent.OrderID,
		orderEvent.TotalPrice,
		"USD",
		"card",
	)
	if err != nil {
		log.Printf("❌ Failed to create payment for order %d: %v", orderEvent.OrderID, err)
		return
	}

	log.Printf("✅ Created payment %s for order %d", payment.ID, orderEvent.OrderID)

	// Publish payment created event
	c.publishPaymentEvent(events.PaymentProcessed, events.PaymentProcessedEvent{
		PaymentID:     payment.ID,
		OrderID:       payment.OrderID,
		UserID:        payment.UserID,
		Amount:        payment.Amount,
		Status:        payment.Status,
		TransactionID: "",
		Timestamp:     time.Now().Format(time.RFC3339),
	})
}

func (c *PaymentConsumer) publishPaymentEvent(routingKey string, event interface{}) {
	if err := c.RabbitMQ.PublishPaymentEvent(c.ctx, routingKey, event); err != nil {
		log.Printf("❌ Failed to publish payment event: %v", err)
	}
}
