package retry

import (
	"context"
	"fmt"
	"time"
)

type RetryFunc func() error

type Config struct {
	MaxAttempts int
	Delay       time.Duration
	Backoff     time.Duration
}

func NewConfig(maxAttempts int) *Config {
	return &Config{
		MaxAttempts: maxAttempts,
		Delay:       time.Second,
		Backoff:     time.Second * 2,
	}
}

func Execute(ctx context.Context, config *Config, fn RetryFunc) error {
	var lastErr error
	
	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		
		err := fn()
		if err == nil {
			return nil
		}
		
		lastErr = err
		
		if attempt < config.MaxAttempts {
			delay := config.Delay + time.Duration(attempt-1)*config.Backoff
			time.Sleep(delay)
		}
	}
	
	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxAttempts, lastErr)
}