# GopherTask
A lightweight concurrent job processing system written in Go.

## Features
- Worker pool using goroutines and channels
- Buffered job queue
- Graceful shutdown via context cancellation
- Status HTTP endpoint

## Why I built this
I wanted to work with concurrency primitives and demonstrate a production style worker pipeline.

## Run it
go run cmd/server/main.go
