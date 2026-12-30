package httpapi

import (
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"dlsitefilter/internal/config"

	"github.com/gin-gonic/gin"
)

const maxVisitors = 65536

type bucket struct {
	tokens  float64
	updated time.Time
}

type visitorLimits struct {
	mu          sync.Mutex
	visitors    map[netip.Addr]bucket
	nextSweep   time.Time
	rate, burst float64
	proxies     []netip.Prefix
}

// NewRateLimit 为同一网站的所有 API 共享按 IP 补充令牌的限流器。
func NewRateLimit(cfg config.Limits) gin.HandlerFunc {
	l := &visitorLimits{
		visitors: make(map[netip.Addr]bucket),
		rate:     float64(cfg.RequestsPerMinute) / 60,
		burst:    float64(cfg.Burst),
	}
	for _, cidr := range cfg.TrustedProxies {
		l.proxies = append(l.proxies, netip.MustParsePrefix(cidr))
	}
	return func(c *gin.Context) {
		if wait := l.take(l.visitor(c)); wait > 0 {
			c.Header("Retry-After", strconv.Itoa(wait))
			c.Header("Cache-Control", "no-store")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"state": "error", "message": "Too many requests."})
			return
		}
		c.Next()
	}
}

func (l *visitorLimits) visitor(c *gin.Context) netip.Addr {
	peer, _ := netip.ParseAddr(c.RemoteIP())
	peer = peer.Unmap()
	values := c.Request.Header.Values("CF-Connecting-IP")
	if len(values) == 1 {
		for _, prefix := range l.proxies {
			if prefix.Contains(peer) {
				if ip, err := netip.ParseAddr(values[0]); err == nil && ip.Zone() == "" {
					return ip.Unmap()
				}
				break
			}
		}
	}
	return peer
}

// 返回需等待的整秒数。定期删除已回满的闲置桶，限制大量不同地址造成的内存占用。
func (l *visitorLimits) take(ip netip.Addr) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.nextSweep) {
		for key, b := range l.visitors {
			if b.tokens+now.Sub(b.updated).Seconds()*l.rate >= l.burst {
				delete(l.visitors, key)
			}
		}
		l.nextSweep = now.Add(time.Minute)
	}
	b, ok := l.visitors[ip]
	if !ok {
		if len(l.visitors) >= maxVisitors {
			return max(1, int(math.Ceil(l.nextSweep.Sub(now).Seconds())))
		}
		b.tokens = l.burst
	} else {
		b.tokens = min(l.burst, b.tokens+now.Sub(b.updated).Seconds()*l.rate)
	}
	if b.tokens < 1 {
		return int(math.Ceil((1 - b.tokens) / l.rate))
	}
	l.visitors[ip] = bucket{tokens: b.tokens - 1, updated: now}
	return 0
}
