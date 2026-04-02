# Go Web Crawler Progress

## Project Goal

This project is a learning-focused Go web crawler with medium complexity.
The target is to build a manageable crawler that:

- starts from a seed URL
- crawls outward to a limited depth
- stores crawled pages locally in SQLite
- supports a simple local search experience
- evolves into a small distributed-style system with master and worker nodes

## Current Structure

```text
/Users/stanleywoo/Dev/Go Web Crawler
  /api
  /cmd
    /master
    /worker
    /search
  /pkg
    /fetchers
      /http
    /parser
    /crawler
    /storage
    /search
    /models
```

## Refactor Strategy

To avoid issues, we will not do a big refactor yet.

We will work in two phases:

### Phase 1: Local MVP

1. Make the project compile again
   - Fix dependencies in `go.mod`
   - Align the fetcher interface and implementation
   - Make sure generated proto code and fetcher code build together

2. Define the local MVP data model
   - `Page`
   - `CrawlTask`
   - `CrawlResult`
   - queue state like `pending`, `done`, and `failed`

3. Add SQLite storage
   - save crawled pages
   - save discovered links
   - save queue state

4. Build a single-process crawl loop
   - start from one seed URL
   - crawl to limited depth
   - store results in SQLite
   - dedupe URLs

5. Add a simple search interface
   - either CLI first or a very small local HTTP endpoint
   - search by title/content
   - return URL, title, snippet

### Phase 2: Distributed Split

6. Split into master and worker
   - this will be much easier once the local crawl loop already works

## Immediate Next Steps

- Review this structure
- Decide whether `crawler.proto` should stay at the repo root for now or move into `api/` later
- Fix `go.mod` dependencies
- Make the repo compile before adding more features

## How We Will Fix `go.mod`

We will handle dependencies in a simple Go-native way:

1. Keep imports in the code accurate
2. Run `go mod tidy`
3. Let Go infer and record required dependencies
4. Rebuild and confirm the dependency graph is correct

Important note:

- `go.mod` declares the direct dependencies your module needs
- `go.sum` records exact versions and checksums
- `go mod tidy` adds missing dependencies and removes unused ones

## Domain Types vs Transport Types

For the local MVP, it helps to keep internal app models separate from gRPC/protobuf models.

- `api` contains transport types
- `pkg/models` contains domain types

### Transport Types in `api`

These are generated from protobuf and are mainly for RPC communication between master and worker.

Examples:

- `api.CrawlTask`
- `api.CrawlResult`
- `api.RegisterRequest`

These types describe how data moves across the network.

### Domain Types in `pkg/models`

These are normal Go structs used by the local crawler, storage layer, and search logic.

Examples:

- `Page`
- `QueueItem`
- `FetchResult`

These types describe how the application thinks about its own data internally.

### Example

Internal domain model:

```go
type Page struct {
    URL         string
    Title       string
    Content     string
    StatusCode  int
    ContentType string
    Depth       int
}
```

RPC transport model:

```go
&api.CrawlResult{
    OriginalUrl: page.URL,
    Content:     page.Content,
    DepthFound:  int32(page.Depth),
}
```

### Why This Separation Helps

- local MVP code stays simple and does not depend on gRPC everywhere
- storage and search logic can use clean internal structs
- protobuf stays focused on network contracts
- later we can add small conversion functions between domain types and transport types

Short version:

- `api` = wire format for RPC
- `pkg/models` = internal application model

## Review Notes

This file is our running checkpoint.
We can update it as milestones are completed.

## Progress Log

### 2026-04-02

Completed today:

- created the initial project structure for `cmd` and `pkg` layers
- added this project progress tracker
- clarified the separation between protobuf transport types and internal domain types
- fixed module dependencies with Go tooling
- confirmed the project builds successfully with `go build ./...`
- initialized Git for the project
- connected the local repository to GitHub
- pushed the initial project state to `origin/main`

Planned next step:

- define the first domain structs in `pkg/models`
- use those structs to guide the SQLite schema design
