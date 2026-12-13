package main

import (
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/bootstrap"
)

func main() {
	if err := ensureAppKey(); err != nil {
		fail(err)
	}

	// Serving (no command given): get the database ready first. See startup.go.
	if len(os.Args) == 1 {
		if err := prepare(); err != nil {
			fail(err)
		}
		embedInBackground()
		installTranscriptionModelInBackground()
	}

	laravel.Run(bootstrap.Options())
}

func fail(err error) {
	console.New(nil, os.Stdout, os.Stderr).Error(err.Error())
	os.Exit(1)
}
