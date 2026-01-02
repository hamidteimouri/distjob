# distjob

`distjob` is a **distributed job runner** for Go applications that allows
cron-like or periodic background jobs to be executed **exactly once across multiple application instances**.

It is designed for **DDD / Clean Architecture** and works entirely at the **application layer**.
The package is **infrastructure-agnostic** and does not depend on Kubernetes, Postgres, Redis, or Kafka directly.

---

## Why distjob?

In clustered environments (multiple pods, containers, or processes):

* Background jobs
* Cleanup tasks
* Periodic reconciliation
* Maintenance loops

are often executed **once per instance**, leading to:

* Duplicate execution
* Race conditions
* Inconsistent state
* Data corruption (especially in financial / crypto systems)

`distjob` solves this problem **inside the application**, not the platform.

---

## Core Idea

> Each job is protected by a **distributed lock**.
> Only one instance can acquire the lock and execute the job at any given time.

* Locking is done via an **interface**
* The actual implementation lives in the infrastructure layer
* The domain remains completely clean

---

## Architecture Fit

`distjob` is intended to live in the **Application Layer**.

```
Domain
 └── Business rules only

Application
 └── distjob (this package)

Infrastructure
 └── Postgres / Redis / etc. lock implementations
```

This follows:

* Dependency Inversion Principle
* Clean Architecture
* Hexagonal Architecture

---

## Package Components

### Job

```go
type Job interface {
    Name() string
    Run(ctx context.Context) error
}
```

Each job must:

* Have a unique name (used as the lock key)
* Be idempotent (recommended)

**Helper:**

```go
type JobFunc struct {
    JobName string
    Handler func(ctx context.Context) error
}

func (j JobFunc) Name() string { return j.JobName }
func (j JobFunc) Run(ctx context.Context) error { return j.Handler(ctx) }
```

---

### DistributedLock

```go
type DistributedLock interface {
    TryLock(key string) (bool, error)
    Unlock(key string) error
}
```

* Implemented in the infrastructure layer
* Can be backed by Postgres, Redis, etc.
* `TryLock` must be **non-blocking**

---

### Runner

The runner:

* Periodically attempts to acquire the job lock
* Executes the job only if the lock is acquired
* Automatically skips execution if another instance is running the job

---

## Basic Usage

### 1. Create a lock implementation (Infrastructure Layer)

Example: Postgres advisory lock

```go
type PostgresLock struct {
    db *sql.DB
}

func (p *PostgresLock) TryLock(key string) (bool, error) {
    var ok bool
    err := p.db.QueryRow(
        `SELECT pg_try_advisory_lock(hashtext($1))`,
        key,
    ).Scan(&ok)
    return ok, err
}

func (p *PostgresLock) Unlock(key string) error {
    _, err := p.db.Exec(
        `SELECT pg_advisory_unlock(hashtext($1))`,
        key,
    )
    return err
}
```

---

### 2. Create a runner (Composition Root)

```go
lock := lockinfra.NewPostgresLock(db)

runner := distjob.New(
    lock,
    distjob.DefaultOptions(30*time.Second),
)
```

---

### 3. Register jobs

```go
runner.Start(distjob.JobFunc{
    JobName: "withdraw_cleanup_crypto",
    Handler: func(ctx context.Context) error {
        service.CancelUnfinishedWithdrawals()
        return nil
    },
})
```

Each job:

* Runs at the configured interval
* Executes on **only one instance at a time**
* Automatically fails over if the instance crashes

---

## Options

```go
type Options struct {
    Interval time.Duration // Job execution interval
    Timeout  time.Duration // Max execution time
    Jitter   time.Duration // Optional random delay
}
```

### Why Jitter?

Jitter helps prevent the **thundering herd problem** when many instances wake up at the same time.

---

## Failure & Failover Behavior

* If an instance crashes while holding the lock:

    * The lock is released automatically (session-based locks)
    * Another instance can acquire the lock on the next tick
* If a job fails:

    * The next scheduled execution will retry
* If the lock is already held:

    * The job execution is skipped silently

---

## Best Practices

### ✔ Make jobs idempotent

Jobs may be retried. Database updates should be atomic.

### ✔ Keep jobs small

Long-running jobs should be split or delegated to workers.

### ✔ Use one job = one responsibility

Avoid combining unrelated logic into a single job.

### ✔ Log job execution

Include job name and instance identifier in logs.

---

## What distjob Is NOT

* ❌ A replacement for Kafka consumers
* ❌ A workflow engine
* ❌ A task queue
* ❌ A Kubernetes CronJob

It is a **lightweight coordination mechanism** for background jobs.

---

## When to Use Kafka Instead

Use Kafka (or another queue) if:

* Tasks are event-driven
* You need parallel processing
* Ordering or replay is important

Use `distjob` when:

* Tasks are time-driven
* Cleanup / reconciliation is needed
* Exactly-once execution per cluster is required

---

## License

MIT (or project-specific)

---

## Summary

`distjob` provides:

* Cluster-safe background jobs
* Infrastructure-agnostic locking
* Clean Architecture compatibility
* Zero dependency on Kubernetes

Perfect for financial, crypto, and distributed backend systems.
