package models

import (
	"sync"
	"time"

	syncmap "github.com/zolstein/sync-map"
)

type activeTimer struct {
	*time.Timer
	ResetAt time.Time
}

type MultiTimer[K comparable] struct {
	protoTimers syncmap.Map[K, time.Duration]
	timers      syncmap.Map[K, *activeTimer]
	signalCh    chan K
	wg          sync.WaitGroup
	StopCh      chan struct{}
}

func NewMultiTimer[K comparable]() *MultiTimer[K] {
	return &MultiTimer[K]{
		StopCh: make(chan struct{}),
	}
}

func (t *MultiTimer[K]) AddSignal(signal K, duration time.Duration) {
	t.protoTimers.Store(signal, duration)
}

func (t *MultiTimer[K]) Start() <-chan K {
	var count int
	t.protoTimers.Range(func(key K, value time.Duration) bool {
		count++
		return true
	})

	t.signalCh = make(chan K, count)

	t.protoTimers.Range(func(signal K, duration time.Duration) bool {
		timer := time.NewTimer(duration)

		t.timers.Store(signal, &activeTimer{
			Timer:   timer,
			ResetAt: time.Now(),
		})
		t.wg.Add(1)

		go func(s K, tm *time.Timer) {
			defer t.wg.Done()
			for {
				select {
				case <-tm.C:
					select {
					case t.signalCh <- s:
					case <-t.StopCh:
						return
					default:
					}
				case <-t.StopCh:
					return
				}
			}
		}(signal, timer)

		return true
	})

	return t.signalCh
}

func (t *MultiTimer[K]) Reset() {
	t.timers.Range(func(signal K, at *activeTimer) bool {
		if duration, ok := t.protoTimers.Load(signal); ok {
			at.Timer.Reset(duration)
			at.ResetAt = time.Now()
		}
		return true
	})
}

func (t *MultiTimer[K]) GetExpiration(signal K) (time.Time, bool) {
	at, ok := t.timers.Load(signal)
	if !ok {
		return time.Time{}, false
	}

	duration, ok := t.protoTimers.Load(signal)
	if !ok {
		return time.Time{}, false
	}

	return at.ResetAt.Add(duration), true
}

func (t *MultiTimer[K]) Stop() {
	close(t.StopCh)
	t.timers.Range(func(signal K, at *activeTimer) bool {
		at.Timer.Stop()
		return true
	})
	t.wg.Wait()
	close(t.signalCh)
}
