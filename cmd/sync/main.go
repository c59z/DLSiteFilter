// Command sync 按上架日期同步作品到独立数据库副本。
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"dlsitefilter/internal/ops"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := ops.Sync(ctx, os.Args[1:], os.Stdout); err != nil && ctx.Err() == nil {
		log.SetFlags(0)
		log.Fatal(err)
	}
}
