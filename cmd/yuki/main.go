// Command yuki 提供项目维护命令。
package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"dlsitefilter/internal/ops"
)

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) == 0 || args[0] != "test" || len(args) > 2 ||
		(len(args) == 2 && args[1] != "backend" && args[1] != "all") {
		log.Fatal("usage: yuki test [backend|all]")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := ops.Test(ctx); err != nil {
		log.Fatal(err)
	}
}
