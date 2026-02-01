package limiter

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newTestClient(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379", DB: 15})
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("skipping: Redis not available: %v", err)
	}
	t.Cleanup(func() {
		client.FlushDB(context.Background())
		client.Close()
	})
	return client
}

func TestBasicAllowDeny(t *testing.T) {
	client := newTestClient(t)
	rl := New(client, 60000, 5)
	ctx := context.Background()

	res := rl.Check(ctx, "basic-test")
	if !res.Allowed {
		t.Fatal("expected first request to be allowed")
	}
	if res.Remaining != 4 {
		t.Fatalf("expected remaining=4, got %d", res.Remaining)
	}
}

func TestBurstExhaustion(t *testing.T) {
	client := newTestClient(t)
	rl := New(client, 60000, 5)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		res := rl.Check(ctx, "burst-test")
		if !res.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	res := rl.Check(ctx, "burst-test")
	if res.Allowed {
		t.Fatal("6th request should be denied")
	}
	if res.RetryAfterMs <= 0 {
		t.Fatal("expected positive retry_after_ms")
	}
}

func TestWindowExpiry(t *testing.T) {
	client := newTestClient(t)
	// Use a 200ms window for fast expiry
	rl := New(client, 200, 2)
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		res := rl.Check(ctx, "expiry-test")
		if !res.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	res := rl.Check(ctx, "expiry-test")
	if res.Allowed {
		t.Fatal("3rd request should be denied")
	}

	time.Sleep(250 * time.Millisecond)

	res = rl.Check(ctx, "expiry-test")
	if !res.Allowed {
		t.Fatal("request after window expiry should be allowed")
	}
}

func TestFailOpenOnRedisError(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379", DB: 15})
	rl := New(client, 60000, 5)
	client.Close() // force errors

	res := rl.Check(context.Background(), "fail-open-test")
	if !res.Allowed {
		t.Fatal("expected fail-open: allowed=true on Redis error")
	}
}

func TestConcurrentRequests(t *testing.T) {
	client := newTestClient(t)
	rl := New(client, 60000, 10)
	ctx := context.Background()

	var (
		mu       sync.Mutex
		allowed  int
		denied   int
		wg       sync.WaitGroup
	)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := rl.Check(ctx, "concurrent-test")
			mu.Lock()
			defer mu.Unlock()
			if res.Allowed {
				allowed++
			} else {
				denied++
			}
		}()
	}

	wg.Wait()

	if allowed != 10 {
		t.Fatalf("expected exactly 10 allowed, got %d", allowed)
	}
	if denied != 10 {
		t.Fatalf("expected exactly 10 denied, got %d", denied)
	}
}
