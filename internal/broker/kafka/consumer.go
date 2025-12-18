package kafka

import (
	"fmt"
	"log/slog"

	"github.com/IBM/sarama"
)

type ConsumerGroupHandler struct {
	Log         *slog.Logger
	ProcessFunc func(msg []byte) error
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		err := h.ProcessFunc(msg.Value)
		if err != nil {
			h.Log.Error("processing failed", slog.Any("err", err))
		}

		session.MarkMessage(msg, "")
	}
	return nil
}

func NewConsumerGroup(brokers []string, groupID string, log *slog.Logger) (sarama.ConsumerGroup, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin

	client, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	return client, nil
}
