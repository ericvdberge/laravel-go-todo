package main

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/bootstrap"
)

func main() {
	// In a container there is no shell to run `./app migrate --force && ./app`,
	// so MIGRATE_ON_START=true runs pending migrations before serving.
	if len(os.Args) == 1 && os.Getenv("MIGRATE_ON_START") == "true" {
		migrate()
	}

	laravel.Run(bootstrap.Options())
}

func migrate() {
	app, err := laravel.New(bootstrap.Options())
	if err == nil {
		err = app.Call(context.Background(), console.New(nil, os.Stdout, os.Stderr), "migrate", "--force")
		_ = app.Close()
	}
	if err != nil {
		console.New(nil, os.Stdout, os.Stderr).Error(err.Error())
		os.Exit(1)
	}
}
