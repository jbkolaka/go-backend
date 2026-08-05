package rabbitmq

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
}

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
}

func NewClient(cfg *Config) (*Client, error) {
	url := "amqp://"
	if cfg.Username != "" {
		url += cfg.Username
		if cfg.Password != "" {
			url += ":" + cfg.Password
		}
		url += "@"
	}
	url += cfg.Host + ":" + cfg.Port + "/"

	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	exchanges := []string{"order_events", "payment_events", "product_events"}
	for _, exchange := range exchanges {
		err = ch.ExchangeDeclare(
			exchange, "topic", true, false, false, false, nil,
		)
		if err != nil {
			return nil, err
		}
	}

	log.Println("✅ RabbitMQ connected successfully")
	return &Client{conn: conn, channel: ch}, nil
}

func (c *Client) Close() error {
	if err := c.channel.Close(); err != nil {
		return err
	}
	return c.conn.Close()
}

func (c *Client) Publish(ctx context.Context, exchange, routingKey string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	return c.channel.PublishWithContext(ctx,
		exchange, routingKey, false, false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         data,
			Timestamp:    time.Now(),
			DeliveryMode: amqp091.Persistent,
		},
	)
}

func (c *Client) PublishOrderEvent(ctx context.Context, routingKey string, event interface{}) error {
	return c.Publish(ctx, "order_events", routingKey, event)
}

func (c *Client) Consume(exchange, routingKey, queueName string) (<-chan amqp091.Delivery, error) {
	q, err := c.channel.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	err = c.channel.QueueBind(q.Name, routingKey, exchange, false, nil)
	if err != nil {
		return nil, err
	}

	return c.channel.Consume(q.Name, "", true, false, false, false, nil)
}
