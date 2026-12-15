package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/rafaeldepontes/gini/internal/project/builder"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	app := builder.NewApplication()
	app.SetContext(ctx)

	if err := app.Execute(); err != nil {
		app.Log.Errorln("\n[ERROR] command failed:", err)
		revert(app)
		os.Exit(1)
	}
}

func revert(app *builder.Application) {
	app.Log.Infoln("reverting changes.")
	if err := app.RevertChanges(); err != nil {
		if _, is := errors.AsType[*os.PathError](err); is {
			app.Log.Errorln("[ERROR] cannot delete root directory...")
			return
		}
		app.Log.Errorln("[ERROR] couldn't revert changes:", err)
	}
}
