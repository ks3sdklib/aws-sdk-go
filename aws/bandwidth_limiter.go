package aws

import (
	"io"
	"sync"
	"time"
)

// BandwidthLimiter 带宽限速器，基于令牌桶算法按字节数限制读取速率。
type BandwidthLimiter struct {
	mu       sync.Mutex
	rate     float64   // 令牌补充速率（字节/秒）
	capacity float64   // 令牌桶容量（允许的突发字节数）
	tokens   float64   // 当前令牌数，可为负表示已预支
	last     time.Time // 上次补充令牌的时间
}

// 最小突发量，保证低速限速时读取仍然平滑。
const minBurst = 10 * 1024

// NewBandwidthLimiter 创建带宽限速器，bytesPerSecond 为每秒字节数，小于等于 0 时返回 nil（不限速）。
func NewBandwidthLimiter(bytesPerSecond int64) *BandwidthLimiter {
	if bytesPerSecond <= 0 {
		return nil
	}
	rate := float64(bytesPerSecond)
	capacity := rate
	if capacity < minBurst {
		capacity = minBurst
	}
	return &BandwidthLimiter{
		rate:     rate,
		capacity: capacity,
		tokens:   capacity,
		last:     time.Now(),
	}
}

// Wait 阻塞直到允许读取 n 个字节。
func (l *BandwidthLimiter) Wait(n int64) {
	if l == nil || l.rate <= 0 || n <= 0 {
		return
	}
	l.mu.Lock()
	now := time.Now()
	if elapsed := now.Sub(l.last).Seconds(); elapsed > 0 {
		l.tokens += elapsed * l.rate
		if l.tokens > l.capacity {
			l.tokens = l.capacity
		}
		l.last = now
	}
	l.tokens -= float64(n)
	var wait time.Duration
	if l.tokens < 0 {
		wait = time.Duration(-l.tokens / l.rate * float64(time.Second))
	}
	l.mu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
}

// bandwidthLimitedReadCloser 按限速器节流的读取器。
type bandwidthLimitedReadCloser struct {
	io.ReadCloser
	limiter *BandwidthLimiter
}

func (r *bandwidthLimitedReadCloser) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if n > 0 {
		r.limiter.Wait(int64(n))
	}
	return n, err
}

// Reset 转发到底层读取器，用于请求重试时重置 CRC 与进度。
func (r *bandwidthLimitedReadCloser) Reset() {
	if t, ok := r.ReadCloser.(interface{ Reset() }); ok {
		t.Reset()
	}
}

// NewBandwidthLimitedReadCloser 用限速器包装读取器。
func NewBandwidthLimitedReadCloser(rc io.ReadCloser, limiter *BandwidthLimiter) io.ReadCloser {
	return &bandwidthLimitedReadCloser{ReadCloser: rc, limiter: limiter}
}
