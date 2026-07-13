# websocket fix: Prevent Goroutine Deadlock in WriteMessage during Concurrent Close

## The Bug

When `Close()` is called concurrently with `WriteMessage()`, a deadlock occurs:
1. `WriteMessage` acquires `writeMu` and blocks on network write
2. `Close()` tries to acquire `writeMu` to send close frame, blocking
3. Neither can proceed → goroutine leak

## The Fix

- Added context cancellation check at entry of `WriteMessage`
- Added double-checked locking pattern in `Close()` to prevent re-entrancy
- Close frame send now uses `isClosedErr` to tolerate already-closed connections

Closes #1
