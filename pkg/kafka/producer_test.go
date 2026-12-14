package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	kafkaGo "github.com/segmentio/kafka-go"
)

type fakeKafkaWriter struct {
	writeError error
	closeError error

	messages []kafkaGo.Message
	closed   bool
}

func (f *fakeKafkaWriter) WriteMessages(
	ctx context.Context,
	messages ...kafkaGo.Message,
) error {
	f.messages = append(f.messages, messages...)
	return f.writeError
}

func (f *fakeKafkaWriter) Close() error {
	f.closed = true
	return f.closeError
}

func TestNewProducer(t *testing.T) {
	producer := NewProducer("localhost:9092", "parking-events")

	if producer == nil {
		t.Fatal("expected producer, got nil")
	}

	writer, ok := producer.Writer.(*kafkaGo.Writer)
	if !ok {
		t.Fatal("expected kafka.Writer")
	}

	if writer.Topic != "parking-events" {
		t.Errorf("got topic %q, want parking-events", writer.Topic)
	}

	if writer.Addr.String() != "localhost:9092" {
		t.Errorf("got address %q, want localhost:9092", writer.Addr.String())
	}

	if err := producer.Close(); err != nil {
		t.Errorf("Close returned error: %v", err)
	}
}

func TestPublishSuccess(t *testing.T) {
	writer := &fakeKafkaWriter{}
	producer := &Producer{Writer: writer}

	event := map[string]string{
		"type": "parking.started",
		"car":  "A123BC",
	}

	err := producer.Publish(context.Background(), event)
	if err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}

	if len(writer.messages) != 1 {
		t.Fatalf("got %d messages, want 1", len(writer.messages))
	}

	message := writer.messages[0]

	if string(message.Key) != "smart-parking" {
		t.Errorf("got key %q, want smart-parking", message.Key)
	}

	var got map[string]string
	if err := json.Unmarshal(message.Value, &got); err != nil {
		t.Fatalf("message contains invalid JSON: %v", err)
	}

	if got["type"] != "parking.started" {
		t.Errorf("got event type %q, want parking.started", got["type"])
	}

	if got["car"] != "A123BC" {
		t.Errorf("got car %q, want A123BC", got["car"])
	}

	if message.Time.IsZero() {
		t.Error("expected message time to be set")
	}
}

func TestPublishJSONError(t *testing.T) {
	writer := &fakeKafkaWriter{}
	producer := &Producer{Writer: writer}

	// Каналы нельзя преобразовать в JSON.
	event := make(chan int)

	err := producer.Publish(context.Background(), event)

	if err == nil {
		t.Fatal("expected JSON encoding error")
	}

	if len(writer.messages) != 0 {
		t.Error("message should not be sent after JSON encoding error")
	}
}

func TestPublishKafkaError(t *testing.T) {
	expectedErr := errors.New("Kafka is unavailable")

	writer := &fakeKafkaWriter{
		writeError: expectedErr,
	}

	producer := &Producer{Writer: writer}

	err := producer.Publish(context.Background(), map[string]string{
		"type": "parking.started",
	})

	if err == nil {
		t.Fatal("expected Kafka publishing error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("got error %v, want wrapped error %v", err, expectedErr)
	}
}

func TestCloseSuccess(t *testing.T) {
	writer := &fakeKafkaWriter{}
	producer := &Producer{Writer: writer}

	err := producer.Close()

	if err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	if !writer.closed {
		t.Error("expected writer to be closed")
	}
}

func TestCloseError(t *testing.T) {
	expectedErr := errors.New("close failed")

	writer := &fakeKafkaWriter{
		closeError: expectedErr,
	}

	producer := &Producer{Writer: writer}

	err := producer.Close()

	if !errors.Is(err, expectedErr) {
		t.Errorf("got error %v, want %v", err, expectedErr)
	}
}
