# Bug Catalog

> Auto-generated from manifest.yaml files. Run `make catalog` to update.

| ID | Category | Title | Detection |
|---|---|---|---|
| `deadlocks/channel_cycle` | deadlock | Channel Receive Cycle | timeout |
| `deadlocks/channel_unbuffered_mismatch` | deadlock | Unbuffered Channel Send Without Receiver | timeout |
| `deadlocks/cond_missed_signal` | deadlock | Missed Cond Signal | timeout |
| `deadlocks/lock_order_inversion` | deadlock | Lock Order Inversion | go-deadlock, timeout |
| `deadlocks/rwmutex_upgrade` | deadlock | RWMutex Upgrade Deadlock | go-deadlock, timeout |
| `leaks/blocked_receive` | leak | Goroutine Blocked on Receive | — |
| `leaks/context_ignored` | leak | Context Cancellation Ignored | — |
| `leaks/timer_not_stopped` | leak | Timer Leak in Hot Loop | staticcheck |
| `livelock/polite_yield` | livelock | Polite Yield Livelock | — |
| `races/counter` | race | Shared Counter Data Race | race |
| `races/double_check` | race | Double-Checked Locking Without Atomics | race |
| `races/map_access` | race | Concurrent Map Access | race |
| `races/slice_append` | race | Concurrent Slice Append Race | race |
| `races/struct_field` | race | Struct Field Data Race | race |
| `races/visibility_flag` | race | Visibility Flag Without Happens-Before | race |

## Detailed Entries

### deadlocks/channel_cycle

**Category:** deadlock

**Title:** Channel Receive Cycle

Two goroutines each wait to receive from the other's channel before
proceeding, creating a circular wait with no sender.

**Variants:**

- `buggy` (buggy.go) — expected: `deadlocks`
- `fixed` (fixed.go) — expected: `correct`

> Channel deadlocks are caught by the Go runtime ("all goroutines are asleep").

---

### deadlocks/channel_unbuffered_mismatch

**Category:** deadlock

**Title:** Unbuffered Channel Send Without Receiver

A goroutine sends on an unbuffered channel with no receiver goroutine,
blocking the sender indefinitely.

**Variants:**

- `buggy` (buggy.go) — expected: `deadlocks`
- `fixed` (fixed.go) — expected: `correct`

> Simplest possible deadlock. Go runtime immediately detects it.

---

### deadlocks/cond_missed_signal

**Category:** deadlock

**Title:** Missed Cond Signal

A condition variable Signal() is called before Wait() registers,
causing the waiter to block forever on a signal that has already been sent.

**Variants:**

- `buggy` (buggy.go) — expected: `deadlocks`
- `fixed` (fixed.go) — expected: `correct`

> Classic condition variable misuse. The fix (always check predicate in a loop) is idiomatic.

---

### deadlocks/lock_order_inversion

**Category:** deadlock

**Title:** Lock Order Inversion

Two goroutines acquire two mutexes in opposite order, causing a deadlock.
Goroutine A: lock mu1, lock mu2. Goroutine B: lock mu2, lock mu1.

**Variants:**

- `buggy` (buggy.go) — expected: `deadlocks`
- `fixed` (fixed.go) — expected: `correct`

> The canonical deadlock. go-deadlock reliably catches this via lock-order tracking.

---

### deadlocks/rwmutex_upgrade

**Category:** deadlock

**Title:** RWMutex Upgrade Deadlock

A goroutine holding an RLock attempts to upgrade to a write Lock without
first releasing the RLock, causing a self-deadlock.

**Variants:**

- `buggy` (buggy.go) — expected: `deadlocks`
- `fixed` (fixed.go) — expected: `correct`

> Single-goroutine self-deadlock. Simpler than lock-order inversion but equally fatal.

---

### leaks/blocked_receive

**Category:** leak

**Title:** Goroutine Blocked on Receive

Goroutines block forever waiting to receive from a channel that
nobody ever sends to. The parent function returns, leaking the goroutines.

**Variants:**

- `buggy` (buggy.go) — expected: `leaks`
- `fixed` (fixed.go) — expected: `correct`

> The most common goroutine leak pattern. Detected by runtime.NumGoroutine() checks.

---

### leaks/context_ignored

**Category:** leak

**Title:** Context Cancellation Ignored

Goroutines perform a work loop without checking ctx.Done(), so they
continue running after the context is cancelled.

**Variants:**

- `buggy` (buggy.go) — expected: `leaks`
- `fixed` (fixed.go) — expected: `correct`

> Context-unaware goroutines are the most common production leak pattern.

---

### leaks/timer_not_stopped

**Category:** leak

**Title:** Timer Leak in Hot Loop

time.After() is called inside a hot loop. Each call creates a new timer
channel that cannot be garbage collected until it fires (1 second later),
causing timer accumulation and memory growth.

**Variants:**

- `buggy` (buggy.go) — expected: `leaks`
- `fixed` (fixed.go) — expected: `correct`

> staticcheck SA1015 flags time.After in loops. A rare case where a static tool wins.

---

### livelock/polite_yield

**Category:** livelock

**Title:** Polite Yield Livelock

Two goroutines each back off when they detect the other is active,
leading to both continuously yielding with no actual progress.
CPU is consumed but no work is done.

**Variants:**

- `buggy` (buggy.go) — expected: `livelocks`
- `fixed` (fixed.go) — expected: `correct`

> Livelock is hardest to detect: CPU is 100% but no progress is made.
Only detectable by observing work completion rate over time.

---

### races/counter

**Category:** race

**Title:** Shared Counter Data Race

Multiple goroutines increment a shared int without synchronization.
Demonstrates the most basic form of write-write race.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_mutex` (fixed_mutex.go) — expected: `correct`
- `fixed_atomic` (fixed_atomic.go) — expected: `correct`
- `fixed_channel` (fixed_channel.go) — expected: `correct`

> Canonical example. Use as the warm-up in Section 6.

---

### races/double_check

**Category:** race

**Title:** Double-Checked Locking Without Atomics

Classic double-checked locking pattern implemented without proper
synchronization. Multiple goroutines can initialize a singleton
concurrently.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_mutex` (fixed_mutex.go) — expected: `correct`
- `fixed_atomic` (fixed_atomic.go) — expected: `correct`

> Demonstrates why sync.Once exists. Subtle in C++, trivially fixed in Go.

---

### races/map_access

**Category:** race

**Title:** Concurrent Map Access

Multiple goroutines read and write a shared map without synchronization.
The Go runtime detects concurrent map access and panics.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_mutex` (fixed_mutex.go) — expected: `correct`
- `fixed_channel` (fixed_channel.go) — expected: `correct`

> Map access races cause a fatal runtime error, making them highly detectable.

---

### races/slice_append

**Category:** race

**Title:** Concurrent Slice Append Race

Multiple goroutines concurrently append to a shared slice.
When the slice grows, the backing array is reallocated, leading to lost
writes and incorrect final length.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_mutex` (fixed_mutex.go) — expected: `correct`
- `fixed_channel` (fixed_channel.go) — expected: `correct`

> Slice append races are subtle because they appear to work at small scale.

---

### races/struct_field

**Category:** race

**Title:** Struct Field Data Race

Goroutines concurrently increment different fields of the same struct
without synchronization. Tests whether the race detector flags accesses
to adjacent struct fields.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_mutex` (fixed_mutex.go) — expected: `correct`
- `fixed_atomic` (fixed_atomic.go) — expected: `correct`

> Tests field-level detection granularity of the race detector.

---

### races/visibility_flag

**Category:** race

**Title:** Visibility Flag Without Happens-Before

A writer sets a bool flag; a reader spin-loops waiting for it.
Without proper synchronization, the reader may never observe the update
due to CPU caching or compiler reordering.

**Variants:**

- `buggy` (buggy.go) — expected: `racy`
- `fixed_atomic` (fixed_atomic.go) — expected: `correct`
- `fixed_channel` (fixed_channel.go) — expected: `correct`

> Demonstrates Go memory model: channel close is the idiomatic happens-before mechanism.

---

