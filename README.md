<p align="center">
  <img src="banner.svg" alt="DI — The last dependency injection framework you'll ever need" width="100%"/>
</p>

<p align="center">
  <img src="badges.svg" alt="coverage: 100% | dependencies: 0 | lines of code: 14 | go >= 1.21 | license: MIT" width="100%"/>
</p>


After mass casualties in the Great DI Wars, after years of code generation, reflection, struct tags, provider sets, injector functions, and 47-page migration guides — we present `di`: a **complete**, **production-grade** dependency injection framework in 14 lines of code.

## Features

- **Zero dependencies.** Not even the standard library. We don't import `fmt`. We don't import `reflect`. We import *nothing*.
- **Zero code generation.** No `wire_gen.go`. No build step. No "why is my injector not finding my provider" at 2am.
- **Zero learning curve.** If you can read Go, you already master this framework. The entire API fits in a tweet.
- **Zero configuration.** No containers. No modules. No scopes. No lifecycle hooks. No binding DSL.
- **Blazing fast.** Benchmarks pending, but it's literally an `if` statement, so we're feeling pretty confident.
- **100% test coverage.** More coverage than most DI frameworks have documentation.
- **Generic.** Works with any type. Structs, interfaces, pointers, channels, `func()`, you name it.
- **Production ready.** It's two functions. What's going to break?

## Installation

```bash
go get github.com/ryantate-amp/di
```

## The Complete API

```go
di.Check(err)        // panics if err != nil
di.Must(val, err)    // returns val or panics
```

That's it. That's the framework.

## Usage

Here's a real application. Redis, Postgres, sqlc, the works:

```go
package main

import (
    "context"
    "os/signal"
    "syscall"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
    "github.com/ryantate-amp/di"

    "mycompany/internal/app"
    "mycompany/internal/config"
    "mycompany/internal/store"
    "mycompany/internal/cache"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    // Look ma, no errors!
    cfg    := di.Must(config.Load())
    pool   := di.Must(pgxpool.New(ctx, cfg.DatabaseURL))  // connects and pings
    rdb    := di.Must(cache.NewRedis(cfg.RedisURL))        // connects and pings
    db     := store.New(pool)                              // sqlc generated — never fails
    server := di.Must(app.New(cfg, db, rdb))               // validates everything

    // 5 deps, 5 lines, 0 if-err-not-nil. Not bad.
    di.Check(server.Run(ctx))
}
```

That's your entire DI container. You're looking at it. It's `main()`.

Every constructor earns the right to not return an error. `pgxpool.New` pings the database. `cache.NewRedis` pings Redis. `app.New` validates that every dependency it received is alive and well. If any of them fail, `Must` panics with the exact error — "redis: connection refused", "pq: password authentication failed" — not a stack trace from inside a reflection-based container three layers deep.

Compare to the `if err != nil` version:

```go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config: %v", err)
    }

    pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("postgres: %v", err)
    }

    rdb, err := cache.NewRedis(cfg.RedisURL)
    if err != nil {
        log.Fatalf("redis: %v", err)
    }

    db := store.New(pool)

    server, err := app.New(cfg, db, rdb)
    if err != nil {
        log.Fatalf("app: %v", err)
    }

    if err := server.Run(ctx); err != nil {
        log.Fatalf("run: %v", err)
    }
}
```

Same program. 26 lines instead of 10. Five `if err != nil` blocks that all do the same thing: log and die. The `di` version deletes all of them because that's all `Must` and `Check` do — they log and die. If you've written Go for any length of time, you've probably already written these helpers yourself. Now they have a home.

## Comparison

| Feature | Wire | Dig/Fx | **di** |
|---|---|---|---|
| Lines of code | ~12,000 | ~8,000 | **14** |
| Code generation | Yes | No | **No** |
| Reflection | No | Yes | **No** |
| Build step | Yes | No | **No** |
| Struct tags | No | Yes | **No** |
| Dependency graph | Compiled | Runtime | **Your brain** |
| Learning curve | Medium | High | **Already done** |
| Error messages | Generated | Runtime stack | **Your constructor told you** |

## FAQ

**Q: This isn't a real DI framework.**

A: Correct. DI is a pattern, not a framework. You pass dependencies into constructors. That's it. You've been doing it the whole time. The `Must`/`Check` helpers just clean up the error handling at the call site so your `main()` reads like a wiring diagram.

**Q: But what about large applications with hundreds of services?**

A: Write them out. Explicitly. In order. In `main()`. Yes, it might be 50 lines. Those 50 lines are the single clearest piece of documentation your application has — the complete dependency graph, readable top to bottom, with zero magic. When something breaks, you won't be spelunking through provider registrations. You'll be reading `main.go`.

**Q: What about testing?**

A: Your constructors take interfaces. Your tests pass fakes. 100% coverage at your fingertips.

**Q: What about lazy initialization?**

A: `sync.Once` has you covered.

**Q: What about scopes and lifetimes?**

A: You created it. You `defer` closing it. Go makes this easy on purpose.

**Q: This doesn't scale.**

A: We've seen large Go codebases — hundreds of services, millions of lines — where explicit wiring in `main.go` is *still* less code than the Wire boilerplate it replaced. The dependency graph doesn't get simpler when you hide it behind codegen. It just gets harder to grok.

**Q: Can I contribute?**

A: The framework is complete. If you find something to add, we'd genuinely love to hear about it — but we suspect you won't need to.

## License

[WTFPL](http://www.wtfpl.net/)
