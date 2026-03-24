package consumer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/coffeeshop/stock-service/internal/config"
	"github.com/coffeeshop/stock-service/internal/messaging/events"
	"github.com/coffeeshop/stock-service/internal/service"
	amqp "github.com/rabbitmq/amqp091-go"
)

type SaleConsumer struct {
	channel      *amqp.Channel
	rabbitCfg    config.RabbitMQConfig
	stockService service.StockService
}

func NewSaleConsumer(
	channel *amqp.Channel,
	rabbitCfg config.RabbitMQConfig,
	stockService service.StockService,
) *SaleConsumer {
	return &SaleConsumer{
		channel:      channel,
		rabbitCfg:    rabbitCfg,
		stockService: stockService,
	}
}

// Start declares the queue, binds it to the exchange, and begins consuming
// This runs in a goroutine launched from main.go
func (c *SaleConsumer) Start(ctx context.Context) error {
	// Declare the queue — creates it if it doesn't exist, no-ops if it does
	// In Java/Spring Boot: @Bean Queue + Binding in RabbitMQConfig
	// In .NET:             channel.QueueDeclare()
	// In Go:               channel.QueueDeclare()
	_, err := c.channel.QueueDeclare(
		c.rabbitCfg.QueueSaleCreated, // queue name
		true,                         // durable — survives RabbitMQ restart
		false,                        // auto-delete — don't delete when unused
		false,                        // exclusive — other connections can use it
		false,                        // no-wait
		nil,                          // arguments
	)
	if err != nil {
		return err
	}

	// Bind queue to exchange with routing key
	// This tells RabbitMQ: "route messages with key 'sale.created' to this queue"
	err = c.channel.QueueBind(
		c.rabbitCfg.QueueSaleCreated, // queue name
		"sale.created",               // routing key
		c.rabbitCfg.Exchange,         // exchange
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// Start consuming messages from the queue
	// Returns a Go channel (not AMQP channel) of Delivery messages
	// In Java/Spring Boot: @RabbitListener blocks automatically
	// In .NET:             BasicConsume with EventingBasicConsumer
	// In Go:               channel.Consume returns a <-chan amqp.Delivery
	msgs, err := c.channel.Consume(
		c.rabbitCfg.QueueSaleCreated, // queue
		"",                           // consumer tag — empty = auto-generated
		false,                        // auto-ack — false means we ack manually
		false,                        // exclusive
		false,                        // no-local
		false,                        // no-wait
		nil,
	)
	if err != nil {
		return err
	}

	log.Printf("SaleConsumer listening on queue: %s", c.rabbitCfg.QueueSaleCreated)

	// Loop forever reading messages from the Go channel
	// Each message arrives as an amqp.Delivery
	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				// Channel was closed — RabbitMQ connection dropped
				log.Println("SaleConsumer: message channel closed")
				return nil
			}

			// Deserialize JSON body into SaleCreatedEvent
			var event events.SaleCreatedEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("SaleConsumer: failed to deserialize message: %v", err)
				// Nack without requeue — malformed message, don't retry forever
				msg.Nack(false, false)
				continue
			}

			// Delegate to service
			if err := c.stockService.HandleSaleCreated(ctx, event); err != nil {
				log.Printf("SaleConsumer: failed to handle event: %v", err)
				// Nack with requeue — processing failed, try again
				msg.Nack(false, true)
				continue
			}

			// Ack — tells RabbitMQ the message was processed successfully
			// Without this, RabbitMQ keeps the message and redelivers it
			// In Java/Spring Boot: automatic with @RabbitListener
			// In .NET:             channel.BasicAck()
			// In Go:               msg.Ack(false)
			msg.Ack(false)

		case <-ctx.Done():
			// Context was cancelled — graceful shutdown
			log.Println("SaleConsumer: context cancelled, stopping")
			return nil
		}
	}
}
