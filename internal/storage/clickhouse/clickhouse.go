package clickhouse

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type Client struct {
	conn driver.Conn
}

func New(addr string) (*Client, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: "iot",
			Username: "default",
			Password: "",
		},
	})
	if err != nil {
		return nil, err
	}

	if err := conn.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping clickhouse: %w", err)
	}

	return &Client{conn: conn}, nil
}

func (c *Client) Save(ctx context.Context, deviceID string, ts time.Time, data map[string]any) error {
	names := make([]string, 0, len(data))
	values := make([]float64, 0, len(data))

	for k, v := range data {
		var floatVal float64
		switch val := v.(type) {
		case float64:
			floatVal = val
		case int:
			floatVal = float64(val)
		default:
			continue
		}

		names = append(names, k)
		values = append(values, floatVal)
	}

	query := `INSERT INTO iot.telemetry (device_id, timestamp, metric_names, metric_values) VALUES (?, ?, ?, ?)`

	return c.conn.Exec(ctx, query, deviceID, ts, names, values)
}
