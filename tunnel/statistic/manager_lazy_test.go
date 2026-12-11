package statistic

import (
	"runtime"
	"testing"
	"time"
)

// The rate ticker must not run until someone reads rates: hotarubi never does,
// and the 1s wakeup dominated its idle CPU.
func TestBlipTickerStartsOnFirstNow(t *testing.T) {
	m := &Manager{}
	before := runtime.NumGoroutine()
	m.Now()
	time.Sleep(20 * time.Millisecond)
	if got := runtime.NumGoroutine(); got != before+1 {
		t.Fatalf("goroutines after first Now = %d, want %d", got, before+1)
	}
	m.Now()
	time.Sleep(20 * time.Millisecond)
	if got := runtime.NumGoroutine(); got != before+1 {
		t.Fatalf("goroutines after second Now = %d, want %d", got, before+1)
	}
}
