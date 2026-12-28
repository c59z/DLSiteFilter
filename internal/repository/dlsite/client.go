// Package dlsite 读取公开作品、标签及分类目录。
package dlsite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"dlsitefilter/internal/domain/syncer"

	"go.uber.org/zap"
)

// ErrRegionRestricted 表示站点将目录请求重定向到地区访问提示页。
var ErrRegionRestricted = errors.New("当前地区无法访问此目录")

const (
	baseURL         = "https://www.dlsite.com"
	maxResponseSize = 32 << 20
	maxAttempts     = 3
)

// Client 由同一任务的所有采集协程共享，首次请求和重试共用一个限速器。
type Client struct {
	logger   *zap.Logger
	http     *http.Client
	endpoint string
	interval time.Duration

	mu   sync.Mutex
	next time.Time
}

// NewClient 创建仅供当前同步任务使用的客户端。
func NewClient(interval time.Duration) *Client {
	return &Client{
		http:     &http.Client{Timeout: 30 * time.Second},
		endpoint: baseURL,
		interval: interval,
	}
}

// WithLogger 在客户端交给工作协程前绑定本次采集的日志。
func (c *Client) WithLogger(logger *zap.Logger) *Client {
	c.logger = logger
	return c
}

// Day 获取一天的数据。每个日期独立退避，limit 为正时仅转换前几条作品。
func (c *Client) Day(ctx context.Context, day string, limit int) ([]syncer.Record, error) {
	attempt := 0
	data, err := c.withRetry(ctx, func() ([]byte, time.Duration, error) {
		attempt++
		data, retry, err := c.fetch(ctx, day)
		if err != nil && c.logger != nil && ctx.Err() == nil {
			c.logger.Warn("作品目录请求失败", zap.String("day", day), zap.Int("attempt", attempt),
				zap.Bool("will_retry", retry >= 0 && attempt < maxAttempts), zap.Error(err))
		}
		return data, retry, err
	})
	if err != nil {
		return nil, err
	}
	return decodeDay(data, day, limit)
}

func (c *Client) withRetry(ctx context.Context, fetch func() ([]byte, time.Duration, error)) ([]byte, error) {
	var retryAt time.Time
	for attempt := 1; ; attempt++ {
		if err := c.waitForSlot(ctx, retryAt); err != nil {
			return nil, err
		}
		data, retry, err := fetch()
		if err == nil {
			return data, nil
		}
		if retry < 0 || attempt == maxAttempts || ctx.Err() != nil {
			return nil, fmt.Errorf("fetch catalog after %d attempt(s): %w", attempt, err)
		}
		backoff := time.Second << (attempt - 1)
		retryAt = time.Now().Add(max(backoff, retry))
	}
}

// 仅在发放请求额度时持锁。等待期间其他协程可能先发出请求或延长冷却时间，唤醒后需重新检查。
func (c *Client) waitForSlot(ctx context.Context, retryAt time.Time) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		c.mu.Lock()
		ready := c.next
		if retryAt.After(ready) {
			ready = retryAt
		}
		now := time.Now()
		if !now.Before(ready) {
			c.next = now.Add(c.interval)
			c.mu.Unlock()
			return nil
		}
		c.mu.Unlock()

		timer := time.NewTimer(time.Until(ready))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// 服务端限流时暂停所有尚未发出的请求，较短的冷却时间不能覆盖较长的。
func (c *Client) pause(delay time.Duration) {
	until := time.Now().Add(delay)
	c.mu.Lock()
	if until.After(c.next) {
		c.next = until
	}
	c.mu.Unlock()
}

// 负等待时间表示请求错误无需重试，零表示使用默认退避。
func (c *Client) fetch(ctx context.Context, day string) ([]byte, time.Duration, error) {
	return c.get(ctx, "/maniax/new/work/api?date="+url.QueryEscape(day), "application/json", "")
}

func (c *Client) get(ctx context.Context, path, accept, locale string) ([]byte, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+path, nil)
	if err != nil {
		return nil, -1, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "DLSiteFilter/1.0")
	client := c.http
	if locale != "" {
		req.AddCookie(&http.Cookie{Name: "locale", Value: locale})
		req.Header.Set("Accept-Language", strings.ReplaceAll(locale, "_", "-"))
		// 拒绝把访问提示页或其他分区的响应当成当前分区的标签目录。
		scoped := *client
		scoped.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		client = &scoped
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	if res.Request != nil && strings.HasSuffix(res.Request.URL.Path, "/restricted-access-notice") {
		return nil, -1, ErrRegionRestricted
	}
	if res.StatusCode != http.StatusOK {
		if res.StatusCode >= 300 && res.StatusCode < 400 {
			if target, err := res.Location(); err == nil && strings.HasSuffix(target.Path, "/restricted-access-notice") {
				return nil, -1, fmt.Errorf("%w (HTTP %d)", ErrRegionRestricted, res.StatusCode)
			}
			return nil, -1, fmt.Errorf("unexpected catalog redirect (HTTP %d)", res.StatusCode)
		}
		retry := -time.Second
		if res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusRequestTimeout || res.StatusCode >= 500 {
			retry = retryAfter(res.Header.Get("Retry-After"))
		}
		if res.StatusCode == http.StatusTooManyRequests {
			c.pause(max(time.Second, retry))
		}
		return nil, retry, fmt.Errorf("catalog HTTP %d", res.StatusCode)
	}
	if accept == "application/json" && strings.HasPrefix(strings.ToLower(res.Header.Get("Content-Type")), "text/html") {
		return nil, -1, fmt.Errorf("目录返回 HTML 页面，预期为 JSON (HTTP %d)", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return nil, 0, fmt.Errorf("read catalog: %w", err)
	}
	if len(data) > maxResponseSize {
		return nil, -1, fmt.Errorf("catalog exceeds %d bytes", maxResponseSize)
	}
	return data, 0, nil
}

func retryAfter(value string) time.Duration {
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if deadline, err := http.ParseTime(value); err == nil {
		return max(time.Until(deadline), 0)
	}
	return 0
}
