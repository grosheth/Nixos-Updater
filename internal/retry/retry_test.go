package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecuteSuccess(t *testing.T) {
	config := NewConfig(3)
	attempts := 0
	
	err := Execute(context.Background(), config, func() error {
		attempts++
		return nil
	})
	
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if attempts != 1 {
		t.Errorf("Expected 1 attempt, got %d", attempts)
	}
}

func TestExecuteRetryAndSuccess(t *testing.T) {
	config := NewConfig(3)
	attempts := 0
	
	err := Execute(context.Background(), config, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary error")
		}
		return nil
	})
	
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestExecuteMaxRetries(t *testing.T) {
	config := NewConfig(2)
	attempts := 0
	
	err := Execute(context.Background(), config, func() error {
		attempts++
		return errors.New("persistent error")
	})
	
	if err == nil {
		t.Error("Expected error after max retries")
	}
	
	if attempts != 2 {
		t.Errorf("Expected 2 attempts, got %d", attempts)
	}
}

func TestExecuteContextCancellation(t *testing.T) {
	config := NewConfig(5)
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	
	err := Execute(ctx, config, func() error {
		attempts++
		time.Sleep(100 * time.Millisecond)
		return errors.New("slow error")
	})
	
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got: %v", err)
	}
	
	if attempts > 2 {
		t.Errorf("Expected few attempts due to cancellation, got %d", attempts)
	}
}

func TestNewConfig(t *testing.T) {
	config := NewConfig(10)
	
	if config.MaxAttempts != 10 {
		t.Errorf("Expected MaxAttempts to be 10, got %d", config.MaxAttempts)
	}
	
	if config.Delay != time.Second {
		t.Errorf("Expected Delay to be 1s, got %v", config.Delay)
	}
	
	if config.Backoff != time.Second*2 {
		t.Errorf("Expected Backoff to be 2s, got %v", config.Backoff)
	}
}