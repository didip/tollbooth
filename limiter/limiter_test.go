package limiter

import (
	"math"
	"testing"
	"testing/synctest"
	"time"
)

func TestConstructor(t *testing.T) {
	lmt := New(nil).SetMax(1)
	if lmt.GetMax() != 1 {
		t.Errorf("Max field is incorrect. Value: %v", lmt.GetMax())
	}
	if lmt.GetMessage() != "You have reached maximum request limit." {
		t.Errorf("Message field is incorrect. Value: %v", lmt.GetMessage())
	}
	if lmt.GetStatusCode() != 429 {
		t.Errorf("StatusCode field is incorrect. Value: %v", lmt.GetStatusCode())
	}
}

func TestConstructorExpiringBuckets(t *testing.T) {
	lmt := New(&ExpirableOptions{DefaultExpirationTTL: time.Second}).SetMax(1)
	if lmt.GetMax() != 1 {
		t.Errorf("Max field is incorrect. Value: %v", lmt.GetMax())
	}
	if lmt.GetMessage() != "You have reached maximum request limit." {
		t.Errorf("Message field is incorrect. Value: %v", lmt.GetMessage())
	}
	if lmt.GetStatusCode() != 429 {
		t.Errorf("StatusCode field is incorrect. Value: %v", lmt.GetStatusCode())
	}
}

func TestLimitReached(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(1).SetBurst(1)
		key := "127.0.0.1|/"

		if lmt.LimitReached(key) == true {
			t.Error("First time count should not reached the limit.")
		}

		if lmt.LimitReached(key) == false {
			t.Error("Second time count should return true because it exceeds 1 request per second.")
		}

		<-time.After(1 * time.Second)
		if lmt.LimitReached(key) == true {
			t.Error("Third time count should not reached the limit because the 1 second window has passed.")
		}
	})
}

func TestFloatingLimitReached(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(0.1).SetBurst(1)
		key := "127.0.0.1|/"

		if lmt.LimitReached(key) == true {
			t.Error("First time count should not reached the limit.")
		}

		if lmt.LimitReached(key) == false {
			t.Error("Second time count should return true because it exceeds 1 request per 10 seconds.")
		}

		<-time.After(7 * time.Second)
		if lmt.LimitReached(key) == false {
			t.Error("Third time count should return true because it exceeds 1 request per 10 seconds.")
		}

		<-time.After(3 * time.Second)
		if lmt.LimitReached(key) == true {
			t.Error("Fourth time count should not reached the limit because the 10 second window has passed.")
		}
	})
}

func TestLimitReachedWithCustomTokenBucketTTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(&ExpirableOptions{DefaultExpirationTTL: time.Second}).SetMax(1).SetBurst(1)
		key := "127.0.0.1|/"

		if lmt.LimitReached(key) == true {
			t.Error("First time count should not reached the limit.")
		}

		if lmt.LimitReached(key) == false {
			t.Error("Second time count should return true because it exceeds 1 request per second.")
		}

		<-time.After(1 * time.Second)
		if lmt.LimitReached(key) == true {
			t.Error("Third time count should not reached the limit because the 1 second window has passed.")
		}
	})
}

func TestMuchHigherMaxRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		numRequests := 1000
		delay := (1 * time.Second) / time.Duration(numRequests)
		lmt := New(nil).SetMax(float64(numRequests)).SetBurst(1)
		key := "127.0.0.1|/"

		for i := range numRequests {
			time.Sleep(delay)
			if lmt.LimitReached(key) == true {
				t.Errorf("N(%v) limit should not be reached.", i)
			}
		}

		if lmt.LimitReached(key) == false {
			t.Errorf("N(%v) limit should be reached because it exceeds %v request per second.", numRequests+2, numRequests)
		}

	})
}

func TestMuchHigherMaxRequestsWithCustomTokenBucketTTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		numRequests := 1000
		delay := (1 * time.Second) / time.Duration(numRequests)
		lmt := New(&ExpirableOptions{DefaultExpirationTTL: time.Minute}).SetMax(float64(numRequests)).SetBurst(1)
		key := "127.0.0.1|/"

		for i := range numRequests {
			time.Sleep(delay)
			if lmt.LimitReached(key) == true {
				t.Errorf("N(%v) limit should not be reached.", i)
			}
		}

		if lmt.LimitReached(key) == false {
			t.Errorf("N(%v) limit should be reached because it exceeds %v request per second.", numRequests+1, numRequests)
		}

	})
}

func TestBurst(t *testing.T) {
	lmt := New(nil).SetMax(1).SetBurst(3)
	key := "127.0.0.1|/"

	for i := range 3 {
		if lmt.LimitReached(key) {
			t.Fatalf("N(%v) request within burst should not reach the limit.", i)
		}
	}

	if !lmt.LimitReached(key) {
		t.Error("Request after the burst should reach the limit.")
	}
}

func TestTokens(t *testing.T) {
	lmt := New(nil).SetMax(1).SetBurst(3)
	key := "127.0.0.1|/"

	lmt.LimitReached(key)

	if tokens := lmt.Tokens(key); tokens != 2 {
		t.Errorf("Expected 2 tokens left. Got: %v", tokens)
	}
}

func TestTokenBucketExpirationTTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(1).SetBurst(1).SetTokenBucketExpirationTTL(50 * time.Millisecond)
		key := "127.0.0.1|/"

		lmt.LimitReached(key)
		if !lmt.LimitReached(key) {
			t.Fatal("Second request should reach the limit.")
		}

		time.Sleep(100 * time.Millisecond)
		if lmt.LimitReached(key) {
			t.Error("Request after the token bucket expired should not reach the limit.")
		}
	})
}

func TestDeleteExpiredTokenBuckets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(1).SetBurst(1).SetTokenBucketExpirationTTL(50 * time.Millisecond)

		lmt.LimitReached("127.0.0.1|/")
		time.Sleep(100 * time.Millisecond)
		lmt.DeleteExpiredTokenBuckets()

		if size := lmt.tokenBuckets.Len(); size != 0 {
			t.Errorf("Expired token buckets should be deleted. Remaining: %v", size)
		}
	})
}

func TestDefaultConfigFreesIdleTokenBuckets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(100).SetBurst(1)

		lmt.LimitReached("idle-client")
		time.Sleep(1500 * time.Millisecond)
		lmt.LimitReached("new-client")

		if size := lmt.tokenBuckets.Len(); size != 1 {
			t.Errorf("Idle token bucket should be freed once it has fully refilled. Buckets: %v", size)
		}
	})
}

func TestDefaultConfigKeepsRefillingTokenBuckets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(1).SetBurst(5)

		for range 5 {
			lmt.LimitReached("busy-client")
		}
		time.Sleep(1 * time.Second)
		lmt.LimitReached("new-client")

		if size := lmt.tokenBuckets.Len(); size != 2 {
			t.Errorf("Token bucket that has not fully refilled should be kept. Buckets: %v", size)
		}
	})
}

func TestDefaultConfigKeepsLimitingContinuousClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		maxRequests := 10.0
		burst := 1
		lmt := New(nil).SetMax(maxRequests).SetBurst(burst)

		allowed := 0
		start := time.Now()
		for time.Since(start) < 1500*time.Millisecond {
			if !lmt.LimitReached("busy-client") {
				allowed++
			}
			time.Sleep(5 * time.Millisecond)
		}

		limit := burst + int(math.Ceil(maxRequests*time.Since(start).Seconds())) + 1
		if allowed > limit {
			t.Errorf("Continuous client should stay limited. Allowed: %v, limit: %v", allowed, limit)
		}
	})
}

func TestZeroRateNeverLimits(t *testing.T) {
	lmt := New(nil).SetMax(0).SetBurst(1)

	for i := range 10 {
		if lmt.LimitReached("client") {
			t.Fatalf("N(%v) request should not reach the limit when max is 0.", i)
		}
	}

	if size := lmt.tokenBuckets.Len(); size != 0 {
		t.Errorf("No token bucket should be stored when max is 0. Buckets: %v", size)
	}
}

func TestNegativeRateNeverLimits(t *testing.T) {
	lmt := New(nil).SetMax(-1).SetBurst(1)

	for i := range 10 {
		if lmt.LimitReached("client") {
			t.Fatalf("N(%v) request should not reach the limit when max is negative.", i)
		}
	}
}

func TestInfiniteRateNeverLimits(t *testing.T) {
	lmt := New(nil).SetMax(math.Inf(1)).SetBurst(1)

	for i := range 10 {
		if lmt.LimitReached("client") {
			t.Fatalf("N(%v) request should not reach the limit when max is infinite.", i)
		}
	}

	if size := lmt.tokenBuckets.Len(); size != 0 {
		t.Errorf("No token bucket should be stored when max is infinite. Buckets: %v", size)
	}
}

func TestNaNRateNeverLimits(t *testing.T) {
	lmt := New(nil).SetMax(math.NaN()).SetBurst(1)

	for i := range 10 {
		if lmt.LimitReached("client") {
			t.Fatalf("N(%v) request should not reach the limit when max is NaN.", i)
		}
	}

	if size := lmt.tokenBuckets.Len(); size != 0 {
		t.Errorf("No token bucket should be stored when max is NaN. Buckets: %v", size)
	}
}

func TestVeryLowRateKeepsLimiting(t *testing.T) {
	lmt := New(nil).SetMax(1e-9).SetBurst(1)

	if lmt.LimitReached("client") {
		t.Error("First request should not reach the limit.")
	}

	if !lmt.LimitReached("client") {
		t.Error("Second request should reach the limit because a token takes about 30 years to refill.")
	}

	if size := lmt.tokenBuckets.Len(); size != 1 {
		t.Errorf("The token bucket should be kept while it refills. Buckets: %v", size)
	}
}

func TestConfiguredDefaultExpirationTTLExpiresFromCreation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(&ExpirableOptions{DefaultExpirationTTL: 500 * time.Millisecond}).SetMax(1).SetBurst(1)

		lmt.LimitReached("busy-client")
		time.Sleep(100 * time.Millisecond)
		if !lmt.LimitReached("busy-client") {
			t.Fatal("Second request within the TTL should reach the limit.")
		}

		time.Sleep(600 * time.Millisecond)
		if lmt.LimitReached("busy-client") {
			t.Error("Token bucket should expire 500ms after it was created, even while in use.")
		}
	})
}

func TestConfiguredTokenBucketExpirationTTLExpiresFromCreation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lmt := New(nil).SetMax(1).SetBurst(1).SetTokenBucketExpirationTTL(500 * time.Millisecond)

		lmt.LimitReached("busy-client")
		time.Sleep(100 * time.Millisecond)
		if !lmt.LimitReached("busy-client") {
			t.Fatal("Second request within the TTL should reach the limit.")
		}

		time.Sleep(600 * time.Millisecond)
		if lmt.LimitReached("busy-client") {
			t.Error("Token bucket should expire 500ms after it was created, even while in use.")
		}
	})
}
