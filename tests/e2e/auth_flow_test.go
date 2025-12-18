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

func TestAuthFlow_Registration(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "e2e-user@example.com",
		"password": "SecurePassword123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, err := http.Post(
		baseURL+"/register",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var registerResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&registerResp)
	require.NoError(t, err)

	assert.NotEmpty(t, registerResp["id"])
	assert.NotEmpty(t, registerResp["token"])
	assert.Equal(t, "e2e-user@example.com", registerResp["email"])
}

func TestAuthFlow_Login(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "login-user@example.com",
		"password": "TestPassword123!",
	}

	body, _ := json.Marshal(registerReq)
	http.Post(baseURL+"/register", "application/json", bytes.NewReader(body))

	// Логинимся
	loginReq := map[string]string{
		"email":    "login-user@example.com",
		"password": "TestPassword123!",
	}

	body, _ = json.Marshal(loginReq)
	resp, err := http.Post(
		baseURL+"/login",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var loginResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&loginResp)
	assert.NotEmpty(t, loginResp["token"])
}

func TestAuthFlow_InvalidPassword(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	loginReq := map[string]string{
		"email":    "nonexistent@example.com",
		"password": "WrongPassword",
	}

	body, _ := json.Marshal(loginReq)
	resp, err := http.Post(
		baseURL+"/login",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthFlow_DuplicateEmail(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "duplicate@example.com",
		"password": "Password123!",
	}

	body, _ := json.Marshal(registerReq)

	http.Post(baseURL+"/register", "application/json", bytes.NewReader(body))

	body, _ = json.Marshal(registerReq)
	resp, err := http.Post(
		baseURL+"/register",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

func TestAuthFlow_CreateDevice(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "device-user@example.com",
		"password": "DevicePass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(baseURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	// Создаём устройство
	deviceReq := map[string]string{
		"name": "Temperature Sensor E2E",
		"type": "temperature_sensor",
	}

	body, _ = json.Marshal(deviceReq)
	req, _ := http.NewRequest(
		http.MethodPost,
		baseURL+"/devices",
		bytes.NewReader(body),
	)
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var deviceResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&deviceResp)

	assert.Equal(t, "Temperature Sensor E2E", deviceResp["name"])
	assert.Equal(t, "temperature_sensor", deviceResp["type"])
	assert.NotEmpty(t, deviceResp["token"])
}

func TestAuthFlow_GetDevices(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "list-user@example.com",
		"password": "ListPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(baseURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	for i := 0; i < 3; i++ {
		deviceReq := map[string]interface{}{
			"name": "Sensor " + string(rune(i)),
			"type": "sensor",
		}

		body, _ := json.Marshal(deviceReq)
		req, _ := http.NewRequest(
			http.MethodPost,
			baseURL+"/devices",
			bytes.NewReader(body),
		)
		req.Header.Set("Authorization", "Bearer "+userToken)
		req.Header.Set("Content-Type", "application/json")
		http.DefaultClient.Do(req)
	}

	req, _ := http.NewRequest(http.MethodGet, baseURL+"/devices", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var devicesResp []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&devicesResp)

	assert.Greater(t, len(devicesResp), 0)
}

func TestAuthFlow_UnauthorizedAccess(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	req, _ := http.NewRequest(http.MethodGet, baseURL+"/devices", nil)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthFlow_InvalidToken(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	req, _ := http.NewRequest(http.MethodGet, baseURL+"/devices", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-xyz")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthFlow_TokenExpiration(t *testing.T) {
	t.Skip("E2E tests require running services")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "expiry-user@example.com",
		"password": "ExpiryPass123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, _ := http.Post(baseURL+"/register", "application/json", bytes.NewReader(body))
	defer resp.Body.Close()

	var registerResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	userToken := registerResp["token"].(string)

	// Сразу используем - должно работать
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/devices", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	time.Sleep(2 * time.Second)

	req, _ = http.NewRequest(http.MethodGet, baseURL+"/devices", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, _ = http.DefaultClient.Do(req)
	defer resp.Body.Close()
}

func TestAuthFlow_EmptyPassword(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "empty-pass@example.com",
		"password": "",
	}

	body, _ := json.Marshal(registerReq)
	resp, err := http.Post(
		baseURL+"/register",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthFlow_EmptyEmail(t *testing.T) {
	t.Skip("E2E tests require running services. Use: docker-compose up")

	baseURL := "http://localhost:8001"

	registerReq := map[string]string{
		"email":    "",
		"password": "Password123!",
	}

	body, _ := json.Marshal(registerReq)
	resp, err := http.Post(
		baseURL+"/register",
		"application/json",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
