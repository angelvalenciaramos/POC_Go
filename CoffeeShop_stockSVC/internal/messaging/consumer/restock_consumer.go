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

type RestockConsumer struct {
	channel      *amqp.Channel
	rabbitCfg    config.RabbitMQConfig
	stockService service.StockService
}

func NewRestockConsumer(
	channel *amqp.Channel,
	rabbitCfg config.RabbitMQConfig,
	stockService service.StockService,
) *RestockConsumer {
	return &RestockConsumer{
		channel:      channel,
		rabbitCfg:    rabbitCfg,
		stockService: stockService,
	}
}

func (c *RestockConsumer) Start(ctx context.Context) error {
	_, err := c.channel.QueueDeclare(
		c.rabbitCfg.QueueRestockCreated,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = c.channel.QueueBind(
		c.rabbitCfg.QueueRestockCreated,
		"restock.created",
		c.rabbitCfg.Exchange,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	msgs, err := c.channel.Consume(
		c.rabbitCfg.QueueRestockCreated,
		"",
		false, // manual ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Printf("RestockConsumer listening on queue: %s", c.rabbitCfg.QueueRestockCreated)

	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				log.Println("RestockConsumer: message channel closed")
				return nil
			}

			var event events.RestockCreatedEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("RestockConsumer: failed to deserialize message: %v", err)
				msg.Nack(false, false)
				continue
			}

			if err := c.stockService.HandleRestockCreated(ctx, event); err != nil {
				log.Printf("RestockConsumer: failed to handle event: %v", err)
				msg.Nack(false, true)
				continue
			}

			msg.Ack(false)

		case <-ctx.Done():
			log.Println("RestockConsumer: context cancelled, stopping")
			return nil
		}
	}
}
