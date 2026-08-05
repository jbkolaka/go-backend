package consumers

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"product_service/internal/elasticsearch"
	"product_service/internal/rabbitmq"
	"product_service/internal/services"
	"shared/events"
)

type EventConsumer struct {
	RabbitMQ      *rabbitmq.Client
	ElasticSearch *elasticsearch.Client
	OrderService  *services.OrderService
	wg            sync.WaitGroup
	ctx           context.Context
	cancel        context.CancelFunc
}

func NewEventConsumer(rmq *rabbitmq.Client, es *elasticsearch.Client, orderService *services.OrderService) *EventConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	return &EventConsumer{
		RabbitMQ:      rmq,
		ElasticSearch: es,
		OrderService:  orderService,
		ctx:           ctx,
		cancel:        cancel,
	}
}

func (c *EventConsumer) Start() {
	go c.consumeUserEvents()
	go c.consumeProductEvents()
	go c.consumeOrderEvents()
	go c.consumePaymentEvents()
	log.Println("📨 Event consumers started")
}

func (c *EventConsumer) Stop() {
	c.cancel()
	c.wg.Wait()
	log.Println("📨 Event consumers stopped")
}

func (c *EventConsumer) consumeUserEvents() {
	c.wg.Add(1)
	defer c.wg.Done()

	messages, err := c.RabbitMQ.Consume("user_events", "#", "product_user_events_queue")
	if err != nil {
		log.Printf("❌ Failed to consume user events: %v", err)
		return
	}

	for {
		select {
		case <-c.ctx.Done():
			return
		case msg := <-messages:
			c.handleUserEvent(msg.Body)
		}
	}
}

func (c *EventConsumer) consumeProductEvents() {
	c.wg.Add(1)
	defer c.wg.Done()

	messages, err := c.RabbitMQ.Consume("product_events", "#", "product_events_queue")
	if err != nil {
		log.Printf("❌ Failed to consume product events: %v", err)
		return
	}

	for {
		select {
		case <-c.ctx.Done():
			return
		case msg := <-messages:
			c.handleProductEvent(msg.Body)
		}
	}
}

func (c *EventConsumer) consumeOrderEvents() {
	c.wg.Add(1)
	defer c.wg.Done()

	messages, err := c.RabbitMQ.Consume("order_events", "#", "product_order_events_queue")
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

func (c *EventConsumer) consumePaymentEvents() {
	c.wg.Add(1)
	defer c.wg.Done()

	messages, err := c.RabbitMQ.Consume("payment_events", "#", "product_payment_events_queue")
	if err != nil {
		log.Printf("❌ Failed to consume payment events: %v", err)
		return
	}

	for {
		select {
		case <-c.ctx.Done():
			return
		case msg := <-messages:
			c.handlePaymentEvent(msg.Body)
		}
	}
}

func (c *EventConsumer) handleUserEvent(body []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("❌ Failed to unmarshal user event: %v", err)
		return
	}

	eventType, _ := event["type"].(string)

	switch eventType {
	case events.UserRegistered:
		var userEvent events.UserRegisteredEvent
		if err := json.Unmarshal(body, &userEvent); err != nil {
			log.Printf("❌ Failed to unmarshal user.registered: %v", err)
			return
		}
		c.indexUser(userEvent)

	case events.UserVerified:
		var userEvent events.UserVerifiedEvent
		if err := json.Unmarshal(body, &userEvent); err != nil {
			log.Printf("❌ Failed to unmarshal user.verified: %v", err)
			return
		}
		log.Printf("✅ User verified: %d", userEvent.UserID)
	}
}

func (c *EventConsumer) handleProductEvent(body []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("❌ Failed to unmarshal product event: %v", err)
		return
	}

	eventType, _ := event["type"].(string)

	switch eventType {
	case events.ProductCreated:
		var productEvent events.ProductCreatedEvent
		if err := json.Unmarshal(body, &productEvent); err != nil {
			log.Printf("❌ Failed to unmarshal product.created: %v", err)
			return
		}
		c.indexProduct(productEvent)

	case events.ProductDeleted:
		var productEvent events.ProductDeletedEvent
		if err := json.Unmarshal(body, &productEvent); err != nil {
			log.Printf("❌ Failed to unmarshal product.deleted: %v", err)
			return
		}
		c.deleteProduct(productEvent.ProductID)
	}
}

func (c *EventConsumer) handleOrderEvent(body []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("❌ Failed to unmarshal order event: %v", err)
		return
	}

	eventType, _ := event["type"].(string)

	switch eventType {
	case events.OrderCreated:
		var orderEvent events.OrderCreatedEvent
		if err := json.Unmarshal(body, &orderEvent); err != nil {
			log.Printf("❌ Failed to unmarshal order.created: %v", err)
			return
		}

		if c.OrderService != nil {
			for _, item := range orderEvent.Items {
				log.Printf("📦 Order created: Reducing stock for product %d by %d", item.ProductID, item.Quantity)
			}
		}
		c.indexOrder(orderEvent)

	case events.OrderUpdated:
		var orderEvent events.OrderUpdatedEvent
		if err := json.Unmarshal(body, &orderEvent); err != nil {
			log.Printf("❌ Failed to unmarshal order.updated: %v", err)
			return
		}
		log.Printf("✅ Order updated: %d - Status: %s", orderEvent.OrderID, orderEvent.Status)
	}
}

func (c *EventConsumer) handlePaymentEvent(body []byte) {
	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("❌ Failed to unmarshal payment event: %v", err)
		return
	}

	eventType, _ := event["type"].(string)

	switch eventType {
	case events.PaymentProcessed:
		var paymentEvent events.PaymentProcessedEvent
		if err := json.Unmarshal(body, &paymentEvent); err != nil {
			log.Printf("❌ Failed to unmarshal payment.processed: %v", err)
			return
		}

		log.Printf("💰 Payment processed for order: %d - Amount: %.2f",
			paymentEvent.OrderID, paymentEvent.Amount)

		if c.OrderService != nil {
			log.Printf("📦 Updating stock for order: %d", paymentEvent.OrderID)
		}

	case events.PaymentFailed:
		var paymentEvent events.PaymentFailedEvent
		if err := json.Unmarshal(body, &paymentEvent); err != nil {
			log.Printf("❌ Failed to unmarshal payment.failed: %v", err)
			return
		}

		log.Printf("❌ Payment failed for order %d: %s",
			paymentEvent.OrderID, paymentEvent.Reason)
	}
}

func (c *EventConsumer) indexUser(userEvent events.UserRegisteredEvent) {
	doc := map[string]interface{}{
		"id":         userEvent.UserID,
		"email":      userEvent.Email,
		"first_name": userEvent.FirstName,
		"last_name":  userEvent.LastName,
		"timestamp":  userEvent.Timestamp,
	}

	if err := c.ElasticSearch.IndexDocument(c.ctx, "users", string(rune(userEvent.UserID)), doc); err != nil {
		log.Printf("❌ Failed to index user: %v", err)
		return
	}
	log.Printf("✅ Indexed user: %d", userEvent.UserID)
}

func (c *EventConsumer) indexProduct(productEvent events.ProductCreatedEvent) {
	doc := map[string]interface{}{
		"id":          productEvent.ProductID,
		"name":        productEvent.Name,
		"description": productEvent.Description,
		"price":       productEvent.Price,
		"quantity":    productEvent.Quantity,
		"user_id":     productEvent.UserID,
		"timestamp":   productEvent.Timestamp,
	}

	if err := c.ElasticSearch.IndexDocument(c.ctx, "products", string(rune(productEvent.ProductID)), doc); err != nil {
		log.Printf("❌ Failed to index product: %v", err)
		return
	}
	log.Printf("✅ Indexed product: %d", productEvent.ProductID)
}

func (c *EventConsumer) indexOrder(orderEvent events.OrderCreatedEvent) {
	doc := map[string]interface{}{
		"id":          orderEvent.OrderID,
		"user_id":     orderEvent.UserID,
		"items":       orderEvent.Items,
		"total_price": orderEvent.TotalPrice,
		"status":      orderEvent.Status,
		"timestamp":   orderEvent.Timestamp,
	}

	if err := c.ElasticSearch.IndexDocument(c.ctx, "orders", string(rune(orderEvent.OrderID)), doc); err != nil {
		log.Printf("❌ Failed to index order: %v", err)
		return
	}
	log.Printf("✅ Indexed order: %d", orderEvent.OrderID)
}

func (c *EventConsumer) deleteProduct(productID int64) {
	if err := c.ElasticSearch.DeleteDocument(c.ctx, "products", string(rune(productID))); err != nil {
		log.Printf("❌ Failed to delete product from index: %v", err)
		return
	}
	log.Printf("✅ Deleted product from index: %d", productID)
}
