package core

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type webVersion struct {
	handler  http.Handler
	release  func()
	requests sync.WaitGroup
}

type liveWebsite struct {
	mu      sync.Mutex
	current *webVersion
}

// ServeHTTP 选取版本和登记请求时持有同一把锁，切换后旧版本不会再接收新请求。
func (w *liveWebsite) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	w.mu.Lock()
	version := w.current
	if version == nil {
		w.mu.Unlock()
		rw.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	version.requests.Add(1)
	w.mu.Unlock()
	defer version.requests.Done()
	version.handler.ServeHTTP(rw, req)
}

func (w *liveWebsite) replace(next *webVersion) {
	w.mu.Lock()
	previous := w.current
	w.current = next
	w.mu.Unlock()

	// 等待旧请求时新版本已可用，数据库连接由最后一批旧请求释放后关闭。
	previous.requests.Wait()
	previous.release()
}

// WatchSnapshots 首次加载失败则中止启动。运行期间仅切换到已成功加载的版本。
func WatchSnapshots(resolve func() (string, error), open func(string) (http.Handler, func(), error), logger *zap.Logger) (http.Handler, func(), error) {
	dir, err := resolve()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve web snapshot: %w", err)
	}
	handler, release, err := open(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("load web snapshot %s: %w", dir, err)
	}
	website := &liveWebsite{current: &webVersion{handler: handler, release: release}}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		defer website.replace(nil)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		var lastError string
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				next, err := website.reload(dir, resolve, open)
				if err != nil {
					if err.Error() != lastError {
						logger.Error("web snapshot reload failed", zap.String("active", dir), zap.Error(err))
						lastError = err.Error()
					}
					continue
				}
				lastError = ""
				if next != dir {
					dir = next
					logger.Info("web snapshot active", zap.String("directory", dir))
				}
			}
		}
	}()
	return website, sync.OnceFunc(func() { close(stop); <-done }), nil
}

func (w *liveWebsite) reload(active string, resolve func() (string, error), open func(string) (http.Handler, func(), error)) (string, error) {
	dir, err := resolve()
	if err != nil || dir == active {
		return active, err
	}
	handler, release, err := open(dir)
	if err != nil {
		return active, fmt.Errorf("load web snapshot %s: %w", dir, err)
	}

	// 初始化期间可能已经回退或再次发布，避免短暂切到失效版本。
	verified, err := resolve()
	if err != nil || verified != dir {
		release()
		return active, err
	}
	w.replace(&webVersion{handler: handler, release: release})
	return dir, nil
}
