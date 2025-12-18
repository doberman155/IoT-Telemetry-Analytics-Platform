package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRedisCache имитирует Redis для тестов
type MockRedisCache struct {
	store    map[string]interface{}
	expiry   map[string]time.Time
	isClosed bool
}

func NewMockRedisCache() *MockRedisCache {
	return &MockRedisCache{
		store:    make(map[string]interface{}),
		expiry:   make(map[string]time.Time),
		isClosed: false,
	}
}

func (m *MockRedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if m.isClosed {
		return errors.New("redis is closed")
	}

	m.store[key] = value

	if ttl > 0 {
		m.expiry[key] = time.Now().Add(ttl)
	}

	return nil
}

func (m *MockRedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	if m.isClosed {
		return nil, errors.New("redis is closed")
	}

	// Проверяем истечение
	if exp, ok := m.expiry[key]; ok {
		if time.Now().After(exp) {
			delete(m.store, key)
			delete(m.expiry, key)
			return nil, errors.New("key expired")
		}
	}

	value, ok := m.store[key]
	if !ok {
		return nil, errors.New("key not found")
	}

	return value, nil
}

func (m *MockRedisCache) Delete(ctx context.Context, key string) error {
	if m.isClosed {
		return errors.New("redis is closed")
	}

	delete(m.store, key)
	delete(m.expiry, key)
	return nil
}

func (m *MockRedisCache) Exists(ctx context.Context, key string) (bool, error) {
	if m.isClosed {
		return false, errors.New("redis is closed")
	}

	if exp, ok := m.expiry[key]; ok {
		if time.Now().After(exp) {
			delete(m.store, key)
			delete(m.expiry, key)
			return false, nil
		}
	}

	_, ok := m.store[key]
	return ok, nil
}

func (m *MockRedisCache) Increment(ctx context.Context, key string, value int64) error {
	if m.isClosed {
		return errors.New("redis is closed")
	}

	current, _ := m.Get(ctx, key)

	var intValue int64 = 0
	if current != nil {
		if iv, ok := current.(int64); ok {
			intValue = iv
		}
	}

	m.store[key] = intValue + value
	return nil
}

func (m *MockRedisCache) Decrement(ctx context.Context, key string, value int64) error {
	if m.isClosed {
		return errors.New("redis is closed")
	}

	current, _ := m.Get(ctx, key)

	var intValue int64 = 0
	if current != nil {
		if iv, ok := current.(int64); ok {
			intValue = iv
		}
	}

	m.store[key] = intValue - value
	return nil
}

func (m *MockRedisCache) Close() error {
	m.isClosed = true
	return nil
}

// TestRedisCache_SetAndGet тестирует установку и получение значения
func TestRedisCache_SetAndGet(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	t.Run("set_and_get_string", func(t *testing.T) {
		key := "test-key"
		value := "test-value"

		err := cache.Set(ctx, key, value, 1*time.Minute)
		require.NoError(t, err)

		retrieved, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})

	t.Run("set_and_get_number", func(t *testing.T) {
		key := "number-key"
		value := 42

		err := cache.Set(ctx, key, value, 1*time.Minute)
		require.NoError(t, err)

		retrieved, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})

	t.Run("set_and_get_map", func(t *testing.T) {
		key := "map-key"
		value := map[string]interface{}{
			"temperature": 23.5,
			"humidity":    65.2,
		}

		err := cache.Set(ctx, key, value, 1*time.Minute)
		require.NoError(t, err)

		retrieved, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})
}

// TestRedisCache_GetNonexistent тестирует получение несуществующего ключа
func TestRedisCache_GetNonexistent(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	_, err := cache.Get(ctx, "nonexistent-key")
	assert.Error(t, err)
	assert.Equal(t, "key not found", err.Error())
}

// TestRedisCache_Expiration тестирует истечение TTL
func TestRedisCache_Expiration(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	t.Run("key_expires", func(t *testing.T) {
		key := "expiring-key"
		err := cache.Set(ctx, key, "value", 1*time.Millisecond)
		require.NoError(t, err)

		// Проверяем сразу же
		val, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, "value", val)

		// Ждём истечения
		time.Sleep(2 * time.Millisecond)

		_, err = cache.Get(ctx, key)
		assert.Error(t, err)
		assert.Equal(t, "key expired", err.Error())
	})

	t.Run("key_with_no_ttl", func(t *testing.T) {
		key := "permanent-key"
		err := cache.Set(ctx, key, "value", 0) // Без TTL
		require.NoError(t, err)

		val, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, "value", val)
	})
}

// TestRedisCache_Delete тестирует удаление ключа
func TestRedisCache_Delete(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	key := "deletable-key"
	cache.Set(ctx, key, "value", 1*time.Minute)

	// Проверяем что ключ есть
	val, err := cache.Get(ctx, key)
	require.NoError(t, err)
	assert.NotNil(t, val)

	// Удаляем
	err = cache.Delete(ctx, key)
	require.NoError(t, err)

	// Проверяем что ключ удалён
	_, err = cache.Get(ctx, key)
	assert.Error(t, err)
}

// TestRedisCache_Exists тестирует проверку существования ключа
func TestRedisCache_Exists(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	t.Run("key_exists", func(t *testing.T) {
		key := "existing-key"
		cache.Set(ctx, key, "value", 1*time.Minute)

		exists, err := cache.Exists(ctx, key)
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("key_not_exists", func(t *testing.T) {
		exists, err := cache.Exists(ctx, "nonexistent-key")
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

// TestRedisCache_Increment тестирует увеличение значения
func TestRedisCache_Increment(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	t.Run("increment_new_key", func(t *testing.T) {
		key := "counter"
		err := cache.Increment(ctx, key, 1)
		require.NoError(t, err)

		val, _ := cache.Get(ctx, key)
		assert.Equal(t, int64(1), val)
	})

	t.Run("increment_existing_key", func(t *testing.T) {
		key := "counter2"
		cache.Set(ctx, key, int64(5), 1*time.Minute)

		err := cache.Increment(ctx, key, 3)
		require.NoError(t, err)

		val, _ := cache.Get(ctx, key)
		assert.Equal(t, int64(8), val)
	})

	t.Run("increment_multiple_times", func(t *testing.T) {
		key := "counter3"

		for i := 0; i < 10; i++ {
			err := cache.Increment(ctx, key, 1)
			require.NoError(t, err)
		}

		val, _ := cache.Get(ctx, key)
		assert.Equal(t, int64(10), val)
	})
}

// TestRedisCache_Decrement тестирует уменьшение значения
func TestRedisCache_Decrement(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	key := "counter"
	cache.Set(ctx, key, int64(10), 1*time.Minute)

	err := cache.Decrement(ctx, key, 3)
	require.NoError(t, err)

	val, _ := cache.Get(ctx, key)
	assert.Equal(t, int64(7), val)
}

// TestRedisCache_ClosedCache тестирует использование закрытого кэша
func TestRedisCache_ClosedCache(t *testing.T) {
	cache := NewMockRedisCache()
	cache.Close()

	ctx := context.Background()

	_, err := cache.Get(ctx, "any-key")
	assert.Error(t, err)
	assert.Equal(t, "redis is closed", err.Error())

	err = cache.Set(ctx, "any-key", "value", 1*time.Minute)
	assert.Error(t, err)
	assert.Equal(t, "redis is closed", err.Error())
}

// TestRedisCache_ManyKeys тестирует работу с большим количеством ключей
func TestRedisCache_ManyKeys(t *testing.T) {
	cache := NewMockRedisCache()
	defer cache.Close()

	ctx := context.Background()

	count := 1000

	t.Run("set_many_keys", func(t *testing.T) {
		for i := 0; i < count; i++ {
			key := "key-" + string(rune(i))
			value := "value-" + string(rune(i))
			err := cache.Set(ctx, key, value, 1*time.Minute)
			require.NoError(t, err)
		}

		assert.Equal(t, count, len(cache.store))
	})

	t.Run("get_all_keys", func(t *testing.T) {
		for i := 0; i < count; i++ {
			key := "key-" + string(rune(i))
			_, err := cache.Get(ctx, key)
			require.NoError(t, err)
		}
	})
}
