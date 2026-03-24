package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/coffeeshop/stock-service/internal/config"
	"github.com/coffeeshop/stock-service/internal/messaging/events"
	amqp "github.com/rabbitmq/amqp091-go"
)

// EventPublisher interface — keeps service decoupled from AMQP implementation
// In Java/Spring Boot: the EventPublisher class wraps RabbitTemplate
// In .NET:             IEventPublisher interface injected via DI
// In Go:               plain interface, wired in main.go
type EventPublisher interface {
	PublishStockLow(ctx context.Context, event events.StockLowEvent) error
}

type eventPublisherImpl struct {
	channel   *amqp.Channel
	rabbitCfg config.RabbitMQConfig
}

func NewEventPublisher(channel *amqp.Channel, rabbitCfg config.RabbitMQConfig) *eventPublisherImpl {
	return &eventPublisherImpl{
		channel:   channel,
		rabbitCfg: rabbitCfg,
	}
}

func (p *eventPublisherImpl) PublishStockLow(ctx context.Context, event events.StockLowEvent) error {
	// Serialize event to JSON
	// In Java/Spring Boot: Jackson does this automatically via RabbitTemplate
	// In .NET:             JsonSerializer.Serialize() or RabbitMQ.Client handles it
	// In Go:               always manual
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to serialize stock.low event: %w", err)
	}

	// Publish to exchange with routing key
	// In Java/Spring Boot: rabbitTemplate.convertAndSend(exchange, routingKey, event)
	// In .NET:             channel.BasicPublish(exchange, routingKey, null, body)
	// In Go:               channel.PublishWithContext(...)
	err = p.channel.PublishWithContext(
		ctx,
		p.rabbitCfg.Exchange,           // exchange
		p.rabbitCfg.RoutingKeyStockLow, // routing key
		false,                          // mandatory — if no queue is bound, drop the message
		false,                          // immediate — deprecated in RabbitMQ 3+, always false
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // survive RabbitMQ restart
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish stock.low event: %w", err)
	}

	log.Printf("Published stock.low for ingredientId=%d", event.IngredientID)
	return nil
}
