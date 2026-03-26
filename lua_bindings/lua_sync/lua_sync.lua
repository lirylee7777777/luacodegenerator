---@meta

error("DO NOT REQUIRE THIS FILE")


---@class sync
sync = {}

-- Cond implements a condition variable, a rendezvous point
-- for goroutines waiting for or announcing the occurrence
-- of an event.
-- 
-- Each Cond has an associated Locker L (often a [*Mutex] or [*RWMutex]),
-- which must be held when changing the condition and
-- when calling the [Cond.Wait] method.
-- 
-- A Cond must not be copied after first use.
-- 
-- In the terminology of [the Go memory model], Cond arranges that
-- a call to [Cond.Broadcast] or [Cond.Signal] “synchronizes before” any Wait call
-- that it unblocks.
-- 
-- For many simple use cases, users will be better off using channels than a
-- Cond (Broadcast corresponds to closing a channel, and Signal corresponds to
-- sending on a channel).
-- 
-- For more on replacements for [sync.Cond], see [Roberto Clapis's series on
-- advanced concurrency patterns], as well as [Bryan Mills's talk on concurrency
-- patterns].
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
-- [Roberto Clapis's series on advanced concurrency patterns]: https:--blogtitle.github.io/categories/concurrency/
-- [Bryan Mills's talk on concurrency patterns]: https:--drive.google.com/file/d/1nPdvhB0PutEJzdCq5ms6UI58dp50fcAN/view
---@class sync.Cond
local Cond = {}
sync.Cond = Cond

---check Type "*sync.Cond"
---@param value? any
---@return boolean
function Cond.Check(value) end

---create Go "sync.Cond"
---@param value? any
---@return sync.Cond|any "*sync.Cond"
function Cond.New(value) end

---create Go "sync.Cond"
---@param value? table|any
---@return sync.Cond|any "*sync.Cond"
function Cond.NewFromTable(value) end

---create Go "sync.Cond"
---@param value? string|any
---@return sync.Cond|any "*sync.Cond"
function Cond.NewFromJson(value) end

---create Go "sync.Cond"
---@param value? userdata|any
---@return sync.Cond|any "*sync.Cond"
function Cond.NewFromUserData(value) end

---L
---sync.Locker
-- L is held while observing or changing the condition
---@type sync.Locker|any
Cond.L = nil


---Broadcast
---func()
-- Broadcast wakes all goroutines waiting on c.
-- 
-- It is allowed but not required for the caller to hold c.L
-- during the call.
function Cond:Broadcast() end


---Signal
---func()
-- Signal wakes one goroutine waiting on c, if there is any.
-- 
-- It is allowed but not required for the caller to hold c.L
-- during the call.
-- 
-- Signal() does not affect goroutine scheduling priority; if other goroutines
-- are attempting to lock c.L, they may be awoken before a "waiting" goroutine.
function Cond:Signal() end


---Wait
---func()
-- Wait atomically unlocks c.L and suspends execution
-- of the calling goroutine. After later resuming execution,
-- Wait locks c.L before returning. Unlike in other systems,
-- Wait cannot return unless awoken by [Cond.Broadcast] or [Cond.Signal].
-- 
-- Because c.L is not locked while Wait is waiting, the caller
-- typically cannot assume that the condition is true when
-- Wait returns. Instead, the caller should Wait in a loop:
-- 
-- 	c.L.Lock()
-- 	for !condition() {
-- 	    c.Wait()
-- 	}
-- 	... make use of condition ...
-- 	c.L.Unlock()
function Cond:Wait() end

-- A Locker represents an object that can be locked and unlocked.
---@class sync.Locker
local Locker = {}
sync.Locker = Locker

---check Type "sync.Locker"
---@param value? any
---@return boolean
function Locker.Check(value) end

---create Go "sync.Locker"
---@param value? any
---@return sync.Locker|any "sync.Locker"
function Locker.New(value) end

---create Go "sync.Locker"
---@param value? table|any
---@return sync.Locker|any "sync.Locker"
function Locker.NewFromTable(value) end

---create Go "sync.Locker"
---@param value? string|any
---@return sync.Locker|any "sync.Locker"
function Locker.NewFromJson(value) end

---create Go "sync.Locker"
---@param value? userdata|any
---@return sync.Locker|any "sync.Locker"
function Locker.NewFromUserData(value) end


---Lock
---func()
function Locker:Lock() end


---Unlock
---func()
function Locker:Unlock() end

-- Map is like a Go map[any]any but is safe for concurrent use
-- by multiple goroutines without additional locking or coordination.
-- Loads, stores, and deletes run in amortized constant time.
-- 
-- The Map type is specialized. Most code should use a plain Go map instead,
-- with separate locking or coordination, for better type safety and to make it
-- easier to maintain other invariants along with the map content.
-- 
-- The Map type is optimized for two common use cases: (1) when the entry for a given
-- key is only ever written once but read many times, as in caches that only grow,
-- or (2) when multiple goroutines read, write, and overwrite entries for disjoint
-- sets of keys. In these two cases, use of a Map may significantly reduce lock
-- contention compared to a Go map paired with a separate [Mutex] or [RWMutex].
-- 
-- The zero Map is empty and ready for use. A Map must not be copied after first use.
-- 
-- In the terminology of [the Go memory model], Map arranges that a write operation
-- “synchronizes before” any read operation that observes the effect of the write, where
-- read and write operations are defined as follows.
-- [Map.Load], [Map.LoadAndDelete], [Map.LoadOrStore], [Map.Swap], [Map.CompareAndSwap],
-- and [Map.CompareAndDelete] are read operations;
-- [Map.Delete], [Map.LoadAndDelete], [Map.Store], and [Map.Swap] are write operations;
-- [Map.LoadOrStore] is a write operation when it returns loaded set to false;
-- [Map.CompareAndSwap] is a write operation when it returns swapped set to true;
-- and [Map.CompareAndDelete] is a write operation when it returns deleted set to true.
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.Map
local Map = {}
sync.Map = Map

---check Type "*sync.Map"
---@param value? any
---@return boolean
function Map.Check(value) end

---create Go "sync.Map"
---@param value? any
---@return sync.Map|any "*sync.Map"
function Map.New(value) end

---create Go "sync.Map"
---@param value? table|any
---@return sync.Map|any "*sync.Map"
function Map.NewFromTable(value) end

---create Go "sync.Map"
---@param value? string|any
---@return sync.Map|any "*sync.Map"
function Map.NewFromJson(value) end

---create Go "sync.Map"
---@param value? userdata|any
---@return sync.Map|any "*sync.Map"
function Map.NewFromUserData(value) end


---Clear
---func()
-- Clear deletes all the entries, resulting in an empty Map.
function Map:Clear() end


---CompareAndDelete
---func(any, any) bool
-- CompareAndDelete deletes the entry for key if its value is equal to old.
-- The old value must be of a comparable type.
-- 
-- If there is no current value for key in the map, CompareAndDelete
-- returns false (even if the old value is the nil interface value).
---@param key any|any "any"
---@param old any|any "any"
---@return boolean|any deleted "bool"
function Map:CompareAndDelete(key, old) end


---CompareAndSwap
---func(any, any, any) bool
-- CompareAndSwap swaps the old and new values for key
-- if the value stored in the map is equal to old.
-- The old value must be of a comparable type.
---@param key any|any "any"
---@param old any|any "any"
---@param new any|any "any"
---@return boolean|any swapped "bool"
function Map:CompareAndSwap(key, old, new) end


---Delete
---func(any)
-- Delete deletes the value for a key.
---@param key any|any "any"
function Map:Delete(key) end


---Load
---func(any) (any, bool)
-- Load returns the value stored in the map for a key, or nil if no
-- value is present.
-- The ok result indicates whether value was found in the map.
---@param key any|any "any"
---@return any|any value "any"
---@return boolean|any ok "bool"
function Map:Load(key) end


---LoadAndDelete
---func(any) (any, bool)
-- LoadAndDelete deletes the value for a key, returning the previous value if any.
-- The loaded result reports whether the key was present.
---@param key any|any "any"
---@return any|any value "any"
---@return boolean|any loaded "bool"
function Map:LoadAndDelete(key) end


---LoadOrStore
---func(any, any) (any, bool)
-- LoadOrStore returns the existing value for the key if present.
-- Otherwise, it stores and returns the given value.
-- The loaded result is true if the value was loaded, false if stored.
---@param key any|any "any"
---@param value any|any "any"
---@return any|any actual "any"
---@return boolean|any loaded "bool"
function Map:LoadOrStore(key, value) end


---Range
---func(func(any, any) bool)
-- Range calls f sequentially for each key and value present in the map.
-- If f returns false, range stops the iteration.
-- 
-- Range does not necessarily correspond to any consistent snapshot of the Map's
-- contents: no key will be visited more than once, but if the value for any key
-- is stored or deleted concurrently (including by f), Range may reflect any
-- mapping for that key from any point during the Range call. Range does not
-- block other methods on the receiver; even f itself may call any method on m.
-- 
-- Range may be O(N) with the number of elements in the map even if f returns
-- false after a constant number of calls.
---@param f function|any "func(any, any) bool"
function Map:Range(f) end


---Store
---func(any, any)
-- Store sets the value for a key.
---@param key any|any "any"
---@param value any|any "any"
function Map:Store(key, value) end


---Swap
---func(any, any) (any, bool)
-- Swap swaps the value for a key and returns the previous value if any.
-- The loaded result reports whether the key was present.
---@param key any|any "any"
---@param value any|any "any"
---@return any|any previous "any"
---@return boolean|any loaded "bool"
function Map:Swap(key, value) end

-- A Mutex is a mutual exclusion lock.
-- The zero value for a Mutex is an unlocked mutex.
-- 
-- A Mutex must not be copied after first use.
-- 
-- In the terminology of [the Go memory model],
-- the n'th call to [Mutex.Unlock] “synchronizes before” the m'th call to [Mutex.Lock]
-- for any n < m.
-- A successful call to [Mutex.TryLock] is equivalent to a call to Lock.
-- A failed call to TryLock does not establish any “synchronizes before”
-- relation at all.
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.Mutex
local Mutex = {}
sync.Mutex = Mutex

---check Type "*sync.Mutex"
---@param value? any
---@return boolean
function Mutex.Check(value) end

---create Go "sync.Mutex"
---@param value? any
---@return sync.Mutex|any "*sync.Mutex"
function Mutex.New(value) end

---create Go "sync.Mutex"
---@param value? table|any
---@return sync.Mutex|any "*sync.Mutex"
function Mutex.NewFromTable(value) end

---create Go "sync.Mutex"
---@param value? string|any
---@return sync.Mutex|any "*sync.Mutex"
function Mutex.NewFromJson(value) end

---create Go "sync.Mutex"
---@param value? userdata|any
---@return sync.Mutex|any "*sync.Mutex"
function Mutex.NewFromUserData(value) end


---Lock
---func()
-- Lock locks m.
-- If the lock is already in use, the calling goroutine
-- blocks until the mutex is available.
function Mutex:Lock() end


---TryLock
---func() bool
-- TryLock tries to lock m and reports whether it succeeded.
-- 
-- Note that while correct uses of TryLock do exist, they are rare,
-- and use of TryLock is often a sign of a deeper problem
-- in a particular use of mutexes.
---@return boolean|any r1 "bool"
function Mutex:TryLock() end


---Unlock
---func()
-- Unlock unlocks m.
-- It is a run-time error if m is not locked on entry to Unlock.
-- 
-- A locked [Mutex] is not associated with a particular goroutine.
-- It is allowed for one goroutine to lock a Mutex and then
-- arrange for another goroutine to unlock it.
function Mutex:Unlock() end

-- Once is an object that will perform exactly one action.
-- 
-- A Once must not be copied after first use.
-- 
-- In the terminology of [the Go memory model],
-- the return from f “synchronizes before”
-- the return from any call of once.Do(f).
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.Once
local Once = {}
sync.Once = Once

---check Type "*sync.Once"
---@param value? any
---@return boolean
function Once.Check(value) end

---create Go "sync.Once"
---@param value? any
---@return sync.Once|any "*sync.Once"
function Once.New(value) end

---create Go "sync.Once"
---@param value? table|any
---@return sync.Once|any "*sync.Once"
function Once.NewFromTable(value) end

---create Go "sync.Once"
---@param value? string|any
---@return sync.Once|any "*sync.Once"
function Once.NewFromJson(value) end

---create Go "sync.Once"
---@param value? userdata|any
---@return sync.Once|any "*sync.Once"
function Once.NewFromUserData(value) end


---Do
---func(func())
-- Do calls the function f if and only if Do is being called for the
-- first time for this instance of [Once]. In other words, given
-- 
-- 	var once Once
-- 
-- if once.Do(f) is called multiple times, only the first call will invoke f,
-- even if f has a different value in each invocation. A new instance of
-- Once is required for each function to execute.
-- 
-- Do is intended for initialization that must be run exactly once. Since f
-- is niladic, it may be necessary to use a function literal to capture the
-- arguments to a function to be invoked by Do:
-- 
-- 	config.once.Do(func() { config.init(filename) })
-- 
-- Because no call to Do returns until the one call to f returns, if f causes
-- Do to be called, it will deadlock.
-- 
-- If f panics, Do considers it to have returned; future calls of Do return
-- without calling f.
---@param f function|any "func()"
function Once:Do(f) end

-- A Pool is a set of temporary objects that may be individually saved and
-- retrieved.
-- 
-- Any item stored in the Pool may be removed automatically at any time without
-- notification. If the Pool holds the only reference when this happens, the
-- item might be deallocated.
-- 
-- A Pool is safe for use by multiple goroutines simultaneously.
-- 
-- Pool's purpose is to cache allocated but unused items for later reuse,
-- relieving pressure on the garbage collector. That is, it makes it easy to
-- build efficient, thread-safe free lists. However, it is not suitable for all
-- free lists.
-- 
-- An appropriate use of a Pool is to manage a group of temporary items
-- silently shared among and potentially reused by concurrent independent
-- clients of a package. Pool provides a way to amortize allocation overhead
-- across many clients.
-- 
-- An example of good use of a Pool is in the fmt package, which maintains a
-- dynamically-sized store of temporary output buffers. The store scales under
-- load (when many goroutines are actively printing) and shrinks when
-- quiescent.
-- 
-- On the other hand, a free list maintained as part of a short-lived object is
-- not a suitable use for a Pool, since the overhead does not amortize well in
-- that scenario. It is more efficient to have such objects implement their own
-- free list.
-- 
-- A Pool must not be copied after first use.
-- 
-- In the terminology of [the Go memory model], a call to Put(x) “synchronizes before”
-- a call to [Pool.Get] returning that same value x.
-- Similarly, a call to New returning x “synchronizes before”
-- a call to Get returning that same value x.
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.Pool
local Pool = {}
sync.Pool = Pool

---check Type "*sync.Pool"
---@param value? any
---@return boolean
function Pool.Check(value) end

---create Go "sync.Pool"
---@param value? any
---@return sync.Pool|any "*sync.Pool"
function Pool.New(value) end

---create Go "sync.Pool"
---@param value? table|any
---@return sync.Pool|any "*sync.Pool"
function Pool.NewFromTable(value) end

---create Go "sync.Pool"
---@param value? string|any
---@return sync.Pool|any "*sync.Pool"
function Pool.NewFromJson(value) end

---create Go "sync.Pool"
---@param value? userdata|any
---@return sync.Pool|any "*sync.Pool"
function Pool.NewFromUserData(value) end

---New
---func() any
-- New optionally specifies a function to generate
-- a value when Get would otherwise return nil.
-- It may not be changed concurrently with calls to Get.
---@type function|any
Pool.New = nil


---Get
---func() any
-- Get selects an arbitrary item from the [Pool], removes it from the
-- Pool, and returns it to the caller.
-- Get may choose to ignore the pool and treat it as empty.
-- Callers should not assume any relation between values passed to [Pool.Put] and
-- the values returned by Get.
-- 
-- If Get would otherwise return nil and p.New is non-nil, Get returns
-- the result of calling p.New.
---@return any|any r1 "any"
function Pool:Get() end


---Put
---func(any)
-- Put adds x to the pool.
---@param x any|any "any"
function Pool:Put(x) end

-- A RWMutex is a reader/writer mutual exclusion lock.
-- The lock can be held by an arbitrary number of readers or a single writer.
-- The zero value for a RWMutex is an unlocked mutex.
-- 
-- A RWMutex must not be copied after first use.
-- 
-- If any goroutine calls [RWMutex.Lock] while the lock is already held by
-- one or more readers, concurrent calls to [RWMutex.RLock] will block until
-- the writer has acquired (and released) the lock, to ensure that
-- the lock eventually becomes available to the writer.
-- Note that this prohibits recursive read-locking.
-- A [RWMutex.RLock] cannot be upgraded into a [RWMutex.Lock],
-- nor can a [RWMutex.Lock] be downgraded into a [RWMutex.RLock].
-- 
-- In the terminology of [the Go memory model],
-- the n'th call to [RWMutex.Unlock] “synchronizes before” the m'th call to Lock
-- for any n < m, just as for [Mutex].
-- For any call to RLock, there exists an n such that
-- the n'th call to Unlock “synchronizes before” that call to RLock,
-- and the corresponding call to [RWMutex.RUnlock] “synchronizes before”
-- the n+1'th call to Lock.
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.RWMutex
local RWMutex = {}
sync.RWMutex = RWMutex

---check Type "*sync.RWMutex"
---@param value? any
---@return boolean
function RWMutex.Check(value) end

---create Go "sync.RWMutex"
---@param value? any
---@return sync.RWMutex|any "*sync.RWMutex"
function RWMutex.New(value) end

---create Go "sync.RWMutex"
---@param value? table|any
---@return sync.RWMutex|any "*sync.RWMutex"
function RWMutex.NewFromTable(value) end

---create Go "sync.RWMutex"
---@param value? string|any
---@return sync.RWMutex|any "*sync.RWMutex"
function RWMutex.NewFromJson(value) end

---create Go "sync.RWMutex"
---@param value? userdata|any
---@return sync.RWMutex|any "*sync.RWMutex"
function RWMutex.NewFromUserData(value) end


---Lock
---func()
-- Lock locks rw for writing.
-- If the lock is already locked for reading or writing,
-- Lock blocks until the lock is available.
function RWMutex:Lock() end


---RLock
---func()
-- RLock locks rw for reading.
-- 
-- It should not be used for recursive read locking; a blocked Lock
-- call excludes new readers from acquiring the lock. See the
-- documentation on the [RWMutex] type.
function RWMutex:RLock() end


---RLocker
---func() sync.Locker
-- RLocker returns a [Locker] interface that implements
-- the [Locker.Lock] and [Locker.Unlock] methods by calling rw.RLock and rw.RUnlock.
---@return sync.Locker|any r1 "sync.Locker"
function RWMutex:RLocker() end


---RUnlock
---func()
-- RUnlock undoes a single [RWMutex.RLock] call;
-- it does not affect other simultaneous readers.
-- It is a run-time error if rw is not locked for reading
-- on entry to RUnlock.
function RWMutex:RUnlock() end


---TryLock
---func() bool
-- TryLock tries to lock rw for writing and reports whether it succeeded.
-- 
-- Note that while correct uses of TryLock do exist, they are rare,
-- and use of TryLock is often a sign of a deeper problem
-- in a particular use of mutexes.
---@return boolean|any r1 "bool"
function RWMutex:TryLock() end


---TryRLock
---func() bool
-- TryRLock tries to lock rw for reading and reports whether it succeeded.
-- 
-- Note that while correct uses of TryRLock do exist, they are rare,
-- and use of TryRLock is often a sign of a deeper problem
-- in a particular use of mutexes.
---@return boolean|any r1 "bool"
function RWMutex:TryRLock() end


---Unlock
---func()
-- Unlock unlocks rw for writing. It is a run-time error if rw is
-- not locked for writing on entry to Unlock.
-- 
-- As with Mutexes, a locked [RWMutex] is not associated with a particular
-- goroutine. One goroutine may [RWMutex.RLock] ([RWMutex.Lock]) a RWMutex and then
-- arrange for another goroutine to [RWMutex.RUnlock] ([RWMutex.Unlock]) it.
function RWMutex:Unlock() end

-- A WaitGroup waits for a collection of goroutines to finish.
-- The main goroutine calls [WaitGroup.Add] to set the number of
-- goroutines to wait for. Then each of the goroutines
-- runs and calls [WaitGroup.Done] when finished. At the same time,
-- [WaitGroup.Wait] can be used to block until all goroutines have finished.
-- 
-- A WaitGroup must not be copied after first use.
-- 
-- In the terminology of [the Go memory model], a call to [WaitGroup.Done]
-- “synchronizes before” the return of any Wait call that it unblocks.
-- 
-- [the Go memory model]: https:--go.dev/ref/mem
---@class sync.WaitGroup
local WaitGroup = {}
sync.WaitGroup = WaitGroup

---check Type "*sync.WaitGroup"
---@param value? any
---@return boolean
function WaitGroup.Check(value) end

---create Go "sync.WaitGroup"
---@param value? any
---@return sync.WaitGroup|any "*sync.WaitGroup"
function WaitGroup.New(value) end

---create Go "sync.WaitGroup"
---@param value? table|any
---@return sync.WaitGroup|any "*sync.WaitGroup"
function WaitGroup.NewFromTable(value) end

---create Go "sync.WaitGroup"
---@param value? string|any
---@return sync.WaitGroup|any "*sync.WaitGroup"
function WaitGroup.NewFromJson(value) end

---create Go "sync.WaitGroup"
---@param value? userdata|any
---@return sync.WaitGroup|any "*sync.WaitGroup"
function WaitGroup.NewFromUserData(value) end


---Add
---func(int)
-- Add adds delta, which may be negative, to the [WaitGroup] counter.
-- If the counter becomes zero, all goroutines blocked on [WaitGroup.Wait] are released.
-- If the counter goes negative, Add panics.
-- 
-- Note that calls with a positive delta that occur when the counter is zero
-- must happen before a Wait. Calls with a negative delta, or calls with a
-- positive delta that start when the counter is greater than zero, may happen
-- at any time.
-- Typically this means the calls to Add should execute before the statement
-- creating the goroutine or other event to be waited for.
-- If a WaitGroup is reused to wait for several independent sets of events,
-- new Add calls must happen after all previous Wait calls have returned.
-- See the WaitGroup example.
---@param delta number|any "int"
function WaitGroup:Add(delta) end


---Done
---func()
-- Done decrements the [WaitGroup] counter by one.
function WaitGroup:Done() end


---Wait
---func()
-- Wait blocks until the [WaitGroup] counter is zero.
function WaitGroup:Wait() end


-- NewCond returns a new Cond with Locker l.

---NewCond
---func(sync.Locker) *sync.Cond
-- NewCond returns a new Cond with Locker l.
---@param l sync.Locker|any "sync.Locker"
---@return sync.Cond|any r1 "*sync.Cond"
function sync.NewCond(l) end


-- OnceFunc returns a function that invokes f only once. The returned function
-- may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.

---OnceFunc
---func(func()) func()
-- OnceFunc returns a function that invokes f only once. The returned function
-- may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.
---@param f function|any "func()"
---@return function|any r1 "func()"
function sync.OnceFunc(f) end


-- OnceValue returns a function that invokes f only once and returns the value
-- returned by f. The returned function may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.

---OnceValue
---func(func() any) func() any
-- OnceValue returns a function that invokes f only once and returns the value
-- returned by f. The returned function may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.
---@param f function|any "func() any"
---@return function|any r1 "func() any"
function sync.OnceValue(f) end


-- OnceValues returns a function that invokes f only once and returns the values
-- returned by f. The returned function may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.

---OnceValues
---func(func() (any, any)) func() (any, any)
-- OnceValues returns a function that invokes f only once and returns the values
-- returned by f. The returned function may be called concurrently.
-- 
-- If f panics, the returned function will panic with the same value on every call.
---@param f function|any "func() (any, any)"
---@return function|any r1 "func() (any, any)"
function sync.OnceValues(f) end



return sync