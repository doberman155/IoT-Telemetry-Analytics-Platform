package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTelemetryFlow_SendData(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "telemetry-user@example.com",
		"password": "TelemetryPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "Temperature Sensor",
		"type": "temperature_sensor",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)
	deviceID := deviceResp["id"].(string)

	telemetryReq := map[string]interface{}{
		"device_id": deviceID,
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"temperature": 23.5,
			"humidity":    65.2,
		},
	}

	body, _ = json.Marshal(telemetryReq)
	req, _ = http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+deviceToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
}

func TestTelemetryFlow_MultipleDataPoints(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "multi-telemetry@example.com",
		"password": "MultiPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "Multi Sensor",
		"type": "multi_sensor",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)
	deviceID := deviceResp["id"].(string)

	for i := 0; i < 10; i++ {
		telemetryReq := map[string]interface{}{
			"device_id": deviceID,
			"timestamp": time.Now().Unix() - int64(i*10),
			"data": map[string]interface{}{
				"temperature": 20.0 + float64(i)*0.5,
				"humidity":    60.0 + float64(i)*0.2,
			},
		}

		body, _ = json.Marshal(telemetryReq)
		req, _ := http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+deviceToken)
		req.Header.Set("Content-Type", "application/json")

		resp, _ = http.DefaultClient.Do(req)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusAccepted, resp.StatusCode)
	}
}

func TestTelemetryFlow_InvalidDeviceToken(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	ingestionURL := "http://localhost:8000"

	telemetryReq := map[string]interface{}{
		"device_id": "550e8400-e29b-41d4-a716-446655440000",
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"temperature": 23.5,
		},
	}

	body, _ := json.Marshal(telemetryReq)
	req, _ := http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer invalid-device-token")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTelemetryFlow_MissingDeviceToken(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	ingestionURL := "http://localhost:8000"

	telemetryReq := map[string]interface{}{
		"device_id": "550e8400-e29b-41d4-a716-446655440000",
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"temperature": 23.5,
		},
	}

	body, _ := json.Marshal(telemetryReq)
	req, _ := http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTelemetryFlow_InvalidJSON(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "invalid-json@example.com",
		"password": "InvalidPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "Test Device",
		"type": "test",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)

	invalidJSON := []byte("{invalid json")
	req, _ = http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(invalidJSON))
	req.Header.Set("Authorization", "Bearer "+deviceToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTelemetryFlow_MissingData(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "missing-data@example.com",
		"password": "MissingPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "Missing Test",
		"type": "test",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)

	incompleteTelemetry := map[string]interface{}{
		"device_id": deviceResp["id"],
	}

	body, _ = json.Marshal(incompleteTelemetry)
	req, _ = http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+deviceToken)
	req.Header.Set("Content-Type", "application/json")

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTelemetryFlow_HighFrequency(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "high-freq@example.com",
		"password": "HighFreqPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "High Freq Sensor",
		"type": "sensor",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)
	deviceID := deviceResp["id"].(string)

	startTime := time.Now()
	successCount := 0

	for i := 0; i < 100; i++ {
		telemetryReq := map[string]interface{}{
			"device_id": deviceID,
			"timestamp": time.Now().Unix(),
			"data": map[string]interface{}{
				"value": float64(i),
			},
		}

		body, _ := json.Marshal(telemetryReq)
		req, _ := http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+deviceToken)
		req.Header.Set("Content-Type", "application/json")

		resp, _ := http.DefaultClient.Do(req)
		if resp.StatusCode == http.StatusAccepted {
			successCount++
		}
		resp.Body.Close()
	}

	duration := time.Since(startTime)

	assert.Greater(t, successCount, 90)

	assert.Less(t, duration.Seconds(), 5.0)
}

func TestTelemetryFlow_LargePayload(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	authURL := "http://localhost:8001"
	ingestionURL := "http://localhost:8000"

	registerReq := map[string]string{
		"email":    "large-payload@example.com",
		"password": "LargePayloadPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(authURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	deviceReq := map[string]string{
		"name": "Large Payload Sensor",
		"type": "sensor",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(http.MethodPost, authURL+"/devices", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)
	deviceToken := deviceResp["token"].(string)
	deviceID := deviceResp["id"].(string)

	largeData := make(map[string]interface{})
	for i := 0; i < 100; i++ {
		largeData["field_"+string(rune(i))] = "value with some text " + string(rune(i))
	}

	telemetryReq := map[string]interface{}{
		"device_id": deviceID,
		"timestamp": time.Now().Unix(),
		"data":      largeData,
	}

	body, _ = json.Marshal(telemetryReq)
	req, _ = http.NewRequest(http.MethodPost, ingestionURL+"/telemetry", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+deviceToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
}
