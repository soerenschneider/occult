package internal

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestReadCancelable_ReturnsResult(t *testing.T) {
	data, err := readCancelable(context.Background(), func() ([]byte, error) {
		return []byte("secret"), nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "secret" {
		t.Errorf("got %q", data)
	}
}

func TestReadCancelable_CancelledWhileBlocking(t *testing.T) {
	block := make(chan struct{})
	defer close(block)

	ctx, cancel := context.WithCancel(context.Background())
	cancelled := false

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	done := make(chan error, 1)
	go func() {
		_, err := readCancelable(ctx, func() ([]byte, error) {
			<-block
			return nil, nil
		}, func() { cancelled = true })
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if !cancelled {
			t.Error("onCancel was not called")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("readCancelable did not return after the context was cancelled")
	}
}
