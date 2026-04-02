# Go Web Crawler

A learning-focused Go project for building a manageable web crawler with a simple search experience.

## Project Goals

- learn Go through a medium-complexity backend project
- crawl from a seed URL to a limited depth
- store crawled pages locally with SQLite
- support a simple search interface over stored content
- evolve into a distributed-style system with master and worker nodes

## Current Architecture Direction

- `api`: protobuf and gRPC transport contracts
- `cmd`: runnable entrypoints such as `master`, `worker`, and `search`
- `pkg/fetchers`: page fetching logic
- `pkg/parser`: HTML parsing and extraction
- `pkg/crawler`: crawl loop, deduplication, and queue rules
- `pkg/storage`: SQLite persistence
- `pkg/search`: search query logic
- `pkg/models`: internal domain models

## Development Plan

### Phase 1: Local MVP

1. Make the project compile and keep dependencies clean
2. Define core domain structs
3. Add SQLite storage
4. Build a single-process crawl loop
5. Add a simple local search interface

### Phase 2: Distributed Split

6. Split the system into master and worker nodes over gRPC

## Current Status

- project structure created
- progress tracker added
- dependencies resolved with Go modules
- project builds successfully
- GitHub repository connected

## Progress Tracking

See [PROJECT_PROGRESS.md](./PROJECT_PROGRESS.md) for the running plan and notes.
