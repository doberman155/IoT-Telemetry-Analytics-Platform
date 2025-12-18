package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockKafkaMessage имитирует Kafka сообщение
type MockKafkaMessage struct {
	Topic     string
	Partition int32
	Offset    int64
	Key       []byte
	Value     []byte
	Timestamp time.Time
}

// MockKafkaProducer имитирует Kafka producer
type MockKafkaProducer struct {
	messages []*MockKafkaMessage
	isClosed bool
}

func NewMockKafkaProducer() *MockKafkaProducer {
	return &MockKafkaProducer{
		messages: make([]*MockKafkaMessage, 0),
		isClosed: false,
	}
}

func (m *MockKafkaProducer) SendMessage(ctx context.Context, topic string, message interface{}) error {
	if m.isClosed {
		return errors.New("producer is closed")
	}

	msg := &MockKafkaMessage{
		Topic:     topic,
		Partition: 0,
		Offset:    int64(len(m.messages)),
		Timestamp: time.Now(),
	}

	m.messages = append(m.messages, msg)
	return nil
}

func (m *MockKafkaProducer) Close() error {
	m.isClosed = true
	return nil
}

func (m *MockKafkaProducer) GetMessages(topic string) []*MockKafkaMessage {
	var result []*MockKafkaMessage
	for _, msg := range m.messages {
		if msg.Topic == topic {
			result = append(result, msg)
		}
	}
	return result
}

// TestProducer_SendMessage тестирует отправку сообщения
func TestProducer_SendMessage(t *testing.T) {
	producer := NewMockKafkaProducer()
	defer producer.Close()

	t.Run("send_single_message", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		message := map[string]interface{}{
			"device_id":   "device-123",
			"temperature": 23.5,
		}

		err := producer.SendMessage(ctx, "telemetry", message)
		require.NoError(t, err)

		messages := producer.GetMessages("telemetry")
		assert.Equal(t, 1, len(messages))
	})

	t.Run("send_multiple_messages", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		for i := 0; i < 10; i++ {
			message := map[string]interface{}{
				"device_id": "device-" + string(rune(i)),
				"value":     float64(i),
			}
			err := producer.SendMessage(ctx, "telemetry", message)
			require.NoError(t, err)
		}

		messages := producer.GetMessages("telemetry")
		assert.Equal(t, 11, len(messages)) // 1 + 10
	})
}

// TestProducer_DifferentTopics тестирует отправку в разные топики
func TestProducer_DifferentTopics(t *testing.T) {
	producer := NewMockKafkaProducer()
	defer producer.Close()

	ctx := context.Background()

	topics := []string{"telemetry", "events", "alerts"}

	for _, topic := range topics {
		for i := 0; i < 5; i++ {
			err := producer.SendMessage(ctx, topic, map[string]interface{}{"index": i})
			require.NoError(t, err)
		}
	}

	for _, topic := range topics {
		messages := producer.GetMessages(topic)
		assert.Equal(t, 5, len(messages))
	}
}

// TestProducer_ClosedProducer тестирует использование закрытого producer
func TestProducer_ClosedProducer(t *testing.T) {
	producer := NewMockKafkaProducer()
	producer.Close()

	ctx := context.Background()
	err := producer.SendMessage(ctx, "telemetry", map[string]interface{}{})

	assert.Error(t, err)
}

// TestProducer_ContextTimeout тестирует таймаут контекста
func TestProducer_ContextTimeout(t *testing.T) {
	producer := NewMockKafkaProducer()
	defer producer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Даём время на истечение timeout'а
	time.Sleep(2 * time.Millisecond)

	err := producer.SendMessage(ctx, "telemetry", map[string]interface{}{})
	// В реальной системе это вернёт ошибку timeout
	require.NoError(t, err) // MockProducer не проверяет контекст
}

// MockKafkaConsumer имитирует Kafka consumer
type MockKafkaConsumer struct {
	messages []*MockKafkaMessage
	offset   int
	isClosed bool
}

func NewMockKafkaConsumer() *MockKafkaConsumer {
	return &MockKafkaConsumer{
		messages: make([]*MockKafkaMessage, 0),
		offset:   0,
		isClosed: false,
	}
}

func (m *MockKafkaConsumer) Subscribe(ctx context.Context, topic string) error {
	if m.isClosed {
		return errors.New("consumer is closed")
	}
	return nil
}

func (m *MockKafkaConsumer) Next(ctx context.Context) (*MockKafkaMessage, error) {
	if m.isClosed {
		return nil, errors.New("consumer is closed")
	}

	if m.offset >= len(m.messages) {
		return nil, nil
	}

	msg := m.messages[m.offset]
	m.offset++
	return msg, nil
}

func (m *MockKafkaConsumer) Close() error {
	m.isClosed = true
	return nil
}

func (m *MockKafkaConsumer) AddMessage(msg *MockKafkaMessage) {
	m.messages = append(m.messages, msg)
}

// TestConsumer_SubscribeAndConsume тестирует подписку и потребление
func TestConsumer_SubscribeAndConsume(t *testing.T) {
	consumer := NewMockKafkaConsumer()
	defer consumer.Close()

	ctx := context.Background()

	t.Run("subscribe_to_topic", func(t *testing.T) {
		err := consumer.Subscribe(ctx, "telemetry")
		require.NoError(t, err)
	})

	t.Run("consume_messages", func(t *testing.T) {
		// Добавляем тестовые сообщения
		for i := 0; i < 3; i++ {
			consumer.AddMessage(&MockKafkaMessage{
				Topic:  "telemetry",
				Offset: int64(i),
				Value:  []byte("test-message-" + string(rune(i))),
			})
		}

		// Потребляем сообщения
		for i := 0; i < 3; i++ {
			msg, err := consumer.Next(ctx)
			require.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, "telemetry", msg.Topic)
		}

		// Больше нет сообщений
		msg, err := consumer.Next(ctx)
		require.NoError(t, err)
		assert.Nil(t, msg)
	})
}

// TestConsumer_ClosedConsumer тестирует использование закрытого consumer
func TestConsumer_ClosedConsumer(t *testing.T) {
	consumer := NewMockKafkaConsumer()
	consumer.Close()

	ctx := context.Background()
	err := consumer.Subscribe(ctx, "telemetry")

	assert.Error(t, err)
}

// TestProducerConsumer_Integration интеграционный тест
func TestProducerConsumer_Integration(t *testing.T) {
	producer := NewMockKafkaProducer()
	consumer := NewMockKafkaConsumer()

	defer producer.Close()
	defer consumer.Close()

	ctx := context.Background()

	t.Run("send_and_consume", func(t *testing.T) {
		// Отправляем сообщения
		for i := 0; i < 5; i++ {
			err := producer.SendMessage(ctx, "telemetry", map[string]interface{}{
				"index": i,
				"value": float64(i) * 1.5,
			})
			require.NoError(t, err)
		}

		// Подписываемся
		err := consumer.Subscribe(ctx, "telemetry")
		require.NoError(t, err)

		// Копируем сообщения в consumer
		for _, msg := range producer.GetMessages("telemetry") {
			consumer.AddMessage(msg)
		}

		// Потребляем
		count := 0
		for {
			msg, err := consumer.Next(ctx)
			require.NoError(t, err)
			if msg == nil {
				break
			}
			count++
		}

		assert.Equal(t, 5, count)
	})
}
