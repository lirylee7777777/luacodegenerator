---@meta

error("DO NOT REQUIRE THIS FILE")


---@class context
context = {}

-- A CancelCauseFunc behaves like a [CancelFunc] but additionally sets the cancellation cause.
-- This cause can be retrieved by calling [Cause] on the canceled Context or on
-- any of its derived Contexts.
-- 
-- If the context has already been canceled, CancelCauseFunc does not set the cause.
-- For example, if childContext is derived from parentContext:
--   - if parentContext is canceled with cause1 before childContext is canceled with cause2,
--     then Cause(parentContext) == Cause(childContext) == cause1
--   - if childContext is canceled with cause2 before parentContext is canceled with cause1,
--     then Cause(parentContext) == cause1 and Cause(childContext) == cause2
---@class context.CancelCauseFunc
local CancelCauseFunc = {}
context.CancelCauseFunc = CancelCauseFunc

---check Type "context.CancelCauseFunc"
---@param value? any
---@return boolean
function CancelCauseFunc.Check(value) end

---create Go "context.CancelCauseFunc"
---@param value? any
---@return context.CancelCauseFunc|any "context.CancelCauseFunc"
function CancelCauseFunc.New(value) end

---create Go "context.CancelCauseFunc"
---@param value? table|any
---@return context.CancelCauseFunc|any "context.CancelCauseFunc"
function CancelCauseFunc.NewFromTable(value) end

---create Go "context.CancelCauseFunc"
---@param value? string|any
---@return context.CancelCauseFunc|any "context.CancelCauseFunc"
function CancelCauseFunc.NewFromJson(value) end

---create Go "context.CancelCauseFunc"
---@param value? userdata|any
---@return context.CancelCauseFunc|any "context.CancelCauseFunc"
function CancelCauseFunc.NewFromUserData(value) end

-- A CancelFunc tells an operation to abandon its work.
-- A CancelFunc does not wait for the work to stop.
-- A CancelFunc may be called by multiple goroutines simultaneously.
-- After the first call, subsequent calls to a CancelFunc do nothing.
---@class context.CancelFunc
local CancelFunc = {}
context.CancelFunc = CancelFunc

---check Type "context.CancelFunc"
---@param value? any
---@return boolean
function CancelFunc.Check(value) end

---create Go "context.CancelFunc"
---@param value? any
---@return context.CancelFunc|any "context.CancelFunc"
function CancelFunc.New(value) end

---create Go "context.CancelFunc"
---@param value? table|any
---@return context.CancelFunc|any "context.CancelFunc"
function CancelFunc.NewFromTable(value) end

---create Go "context.CancelFunc"
---@param value? string|any
---@return context.CancelFunc|any "context.CancelFunc"
function CancelFunc.NewFromJson(value) end

---create Go "context.CancelFunc"
---@param value? userdata|any
---@return context.CancelFunc|any "context.CancelFunc"
function CancelFunc.NewFromUserData(value) end

-- A Context carries a deadline, a cancellation signal, and other values across
-- API boundaries.
-- 
-- Context's methods may be called by multiple goroutines simultaneously.
---@class context.Context
local Context = {}
context.Context = Context

---check Type "context.Context"
---@param value? any
---@return boolean
function Context.Check(value) end

---create Go "context.Context"
---@param value? any
---@return context.Context|any "context.Context"
function Context.New(value) end

---create Go "context.Context"
---@param value? table|any
---@return context.Context|any "context.Context"
function Context.NewFromTable(value) end

---create Go "context.Context"
---@param value? string|any
---@return context.Context|any "context.Context"
function Context.NewFromJson(value) end

---create Go "context.Context"
---@param value? userdata|any
---@return context.Context|any "context.Context"
function Context.NewFromUserData(value) end


---Deadline
---func() (time.Time, bool)
-- Deadline returns the time when work done on behalf of this context
-- should be canceled. Deadline returns ok==false when no deadline is
-- set. Successive calls to Deadline return the same results.
---@return time.Time|any deadline "time.Time"
---@return boolean|any ok "bool"
function Context:Deadline() end


---Done
---func() <-chan struct
-- Done returns a channel that's closed when work done on behalf of this
-- context should be canceled. Done may return nil if this context can
-- never be canceled. Successive calls to Done return the same value.
-- The close of the Done channel may happen asynchronously,
-- after the cancel function returns.
-- 
-- WithCancel arranges for Done to be closed when cancel is called;
-- WithDeadline arranges for Done to be closed when the deadline
-- expires; WithTimeout arranges for Done to be closed when the timeout
-- elapses.
-- 
-- Done is provided for use in select statements:
-- 
--  -- Stream generates values with DoSomething and sends them to out
--  -- until DoSomething returns an error or ctx.Done is closed.
--  func Stream(ctx context.Context, out chan<- Value) error {
--  	for {
--  		v, err := DoSomething(ctx)
--  		if err != nil {
--  			return err
--  		}
--  		select {
--  		case <-ctx.Done():
--  			return ctx.Err()
--  		case out <- v:
--  		}
--  	}
--  }
-- 
-- See https:--blog.golang.org/pipelines for more examples of how to use
-- a Done channel for cancellation.
---@return chan|any r1 "<-chan struct"
function Context:Done() end


---Err
---func() error
-- If Done is not yet closed, Err returns nil.
-- If Done is closed, Err returns a non-nil error explaining why:
-- DeadlineExceeded if the context's deadline passed,
-- or Canceled if the context was canceled for some other reason.
-- After Err returns a non-nil error, successive calls to Err return the same error.
---@return string|nil|any r1 "error"
function Context:Err() end


---Value
---func(any) any
-- Value returns the value associated with this context for key, or nil
-- if no value is associated with key. Successive calls to Value with
-- the same key returns the same result.
-- 
-- Use context values only for request-scoped data that transits
-- processes and API boundaries, not for passing optional parameters to
-- functions.
-- 
-- A key identifies a specific value in a Context. Functions that wish
-- to store values in Context typically allocate a key in a global
-- variable then use that key as the argument to context.WithValue and
-- Context.Value. A key can be any type that supports equality;
-- packages should define keys as an unexported type to avoid
-- collisions.
-- 
-- Packages that define a Context key should provide type-safe accessors
-- for the values stored using that key:
-- 
-- 	-- Package user defines a User type that's stored in Contexts.
-- 	package user
-- 
-- 	import "context"
-- 
-- 	-- User is the type of value stored in the Contexts.
-- 	type User struct {...}
-- 
-- 	-- key is an unexported type for keys defined in this package.
-- 	-- This prevents collisions with keys defined in other packages.
-- 	type key int
-- 
-- 	-- userKey is the key for user.User values in Contexts. It is
-- 	-- unexported; clients use user.NewContext and user.FromContext
-- 	-- instead of using this key directly.
-- 	var userKey key
-- 
-- 	-- NewContext returns a new Context that carries value u.
-- 	func NewContext(ctx context.Context, u *User) context.Context {
-- 		return context.WithValue(ctx, userKey, u)
-- 	}
-- 
-- 	-- FromContext returns the User value stored in ctx, if any.
-- 	func FromContext(ctx context.Context) (*User, bool) {
-- 		u, ok := ctx.Value(userKey).(*User)
-- 		return u, ok
-- 	}
---@param key any|any "any"
---@return any|any r1 "any"
function Context:Value(key) end


-- AfterFunc arranges to call f in its own goroutine after ctx is canceled.
-- If ctx is already canceled, AfterFunc calls f immediately in its own goroutine.
-- 
-- Multiple calls to AfterFunc on a context operate independently;
-- one does not replace another.
-- 
-- Calling the returned stop function stops the association of ctx with f.
-- It returns true if the call stopped f from being run.
-- If stop returns false,
-- either the context is canceled and f has been started in its own goroutine;
-- or f was already stopped.
-- The stop function does not wait for f to complete before returning.
-- If the caller needs to know whether f is completed,
-- it must coordinate with f explicitly.
-- 
-- If ctx has a "AfterFunc(func()) func() bool" method,
-- AfterFunc will use it to schedule the call.

---AfterFunc
---func(context.Context, func()) func() bool
-- AfterFunc arranges to call f in its own goroutine after ctx is canceled.
-- If ctx is already canceled, AfterFunc calls f immediately in its own goroutine.
-- 
-- Multiple calls to AfterFunc on a context operate independently;
-- one does not replace another.
-- 
-- Calling the returned stop function stops the association of ctx with f.
-- It returns true if the call stopped f from being run.
-- If stop returns false,
-- either the context is canceled and f has been started in its own goroutine;
-- or f was already stopped.
-- The stop function does not wait for f to complete before returning.
-- If the caller needs to know whether f is completed,
-- it must coordinate with f explicitly.
-- 
-- If ctx has a "AfterFunc(func()) func() bool" method,
-- AfterFunc will use it to schedule the call.
---@param ctx context.Context|any "context.Context"
---@param f function|any "func()"
---@return function|any stop "func() bool"
function context.AfterFunc(ctx, f) end


-- Background returns a non-nil, empty [Context]. It is never canceled, has no
-- values, and has no deadline. It is typically used by the main function,
-- initialization, and tests, and as the top-level Context for incoming
-- requests.

---Background
---func() context.Context
-- Background returns a non-nil, empty [Context]. It is never canceled, has no
-- values, and has no deadline. It is typically used by the main function,
-- initialization, and tests, and as the top-level Context for incoming
-- requests.
---@return context.Context|any r1 "context.Context"
function context.Background() end


-- Cause returns a non-nil error explaining why c was canceled.
-- The first cancellation of c or one of its parents sets the cause.
-- If that cancellation happened via a call to CancelCauseFunc(err),
-- then [Cause] returns err.
-- Otherwise Cause(c) returns the same value as c.Err().
-- Cause returns nil if c has not been canceled yet.

---Cause
---func(context.Context) error
-- Cause returns a non-nil error explaining why c was canceled.
-- The first cancellation of c or one of its parents sets the cause.
-- If that cancellation happened via a call to CancelCauseFunc(err),
-- then [Cause] returns err.
-- Otherwise Cause(c) returns the same value as c.Err().
-- Cause returns nil if c has not been canceled yet.
---@param c context.Context|any "context.Context"
---@return string|nil|any r1 "error"
function context.Cause(c) end


-- TODO returns a non-nil, empty [Context]. Code should use context.TODO when
-- it's unclear which Context to use or it is not yet available (because the
-- surrounding function has not yet been extended to accept a Context
-- parameter).

---TODO
---func() context.Context
-- TODO returns a non-nil, empty [Context]. Code should use context.TODO when
-- it's unclear which Context to use or it is not yet available (because the
-- surrounding function has not yet been extended to accept a Context
-- parameter).
---@return context.Context|any r1 "context.Context"
function context.TODO() end


-- WithCancel returns a derived context that points to the parent context
-- but has a new Done channel. The returned context's Done channel is closed
-- when the returned cancel function is called or when the parent context's
-- Done channel is closed, whichever happens first.
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete.

---WithCancel
---func(context.Context) (context.Context, context.CancelFunc)
-- WithCancel returns a derived context that points to the parent context
-- but has a new Done channel. The returned context's Done channel is closed
-- when the returned cancel function is called or when the parent context's
-- Done channel is closed, whichever happens first.
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete.
---@param parent context.Context|any "context.Context"
---@return context.Context|any ctx "context.Context"
---@return context.CancelFunc|any cancel "context.CancelFunc"
function context.WithCancel(parent) end


-- WithCancelCause behaves like [WithCancel] but returns a [CancelCauseFunc] instead of a [CancelFunc].
-- Calling cancel with a non-nil error (the "cause") records that error in ctx;
-- it can then be retrieved using Cause(ctx).
-- Calling cancel with nil sets the cause to Canceled.
-- 
-- Example use:
-- 
-- 	ctx, cancel := context.WithCancelCause(parent)
-- 	cancel(myError)
-- 	ctx.Err() -- returns context.Canceled
-- 	context.Cause(ctx) -- returns myError

---WithCancelCause
---func(context.Context) (context.Context, context.CancelCauseFunc)
-- WithCancelCause behaves like [WithCancel] but returns a [CancelCauseFunc] instead of a [CancelFunc].
-- Calling cancel with a non-nil error (the "cause") records that error in ctx;
-- it can then be retrieved using Cause(ctx).
-- Calling cancel with nil sets the cause to Canceled.
-- 
-- Example use:
-- 
-- 	ctx, cancel := context.WithCancelCause(parent)
-- 	cancel(myError)
-- 	ctx.Err() -- returns context.Canceled
-- 	context.Cause(ctx) -- returns myError
---@param parent context.Context|any "context.Context"
---@return context.Context|any ctx "context.Context"
---@return context.CancelCauseFunc|any cancel "context.CancelCauseFunc"
function context.WithCancelCause(parent) end


-- WithDeadline returns a derived context that points to the parent context
-- but has the deadline adjusted to be no later than d. If the parent's
-- deadline is already earlier than d, WithDeadline(parent, d) is semantically
-- equivalent to parent. The returned [Context.Done] channel is closed when
-- the deadline expires, when the returned cancel function is called,
-- or when the parent context's Done channel is closed, whichever happens first.
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete.

---WithDeadline
---func(context.Context, time.Time) (context.Context, context.CancelFunc)
-- WithDeadline returns a derived context that points to the parent context
-- but has the deadline adjusted to be no later than d. If the parent's
-- deadline is already earlier than d, WithDeadline(parent, d) is semantically
-- equivalent to parent. The returned [Context.Done] channel is closed when
-- the deadline expires, when the returned cancel function is called,
-- or when the parent context's Done channel is closed, whichever happens first.
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete.
---@param parent context.Context|any "context.Context"
---@param d time.Time|any "time.Time"
---@return context.Context|any r1 "context.Context"
---@return context.CancelFunc|any r2 "context.CancelFunc"
function context.WithDeadline(parent, d) end


-- WithDeadlineCause behaves like [WithDeadline] but also sets the cause of the
-- returned Context when the deadline is exceeded. The returned [CancelFunc] does
-- not set the cause.

---WithDeadlineCause
---func(context.Context, time.Time, error) (context.Context, context.CancelFunc)
-- WithDeadlineCause behaves like [WithDeadline] but also sets the cause of the
-- returned Context when the deadline is exceeded. The returned [CancelFunc] does
-- not set the cause.
---@param parent context.Context|any "context.Context"
---@param d time.Time|any "time.Time"
---@param cause string|nil|any "error"
---@return context.Context|any r1 "context.Context"
---@return context.CancelFunc|any r2 "context.CancelFunc"
function context.WithDeadlineCause(parent, d, cause) end


-- WithTimeout returns WithDeadline(parent, time.Now().Add(timeout)).
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete:
-- 
-- 	func slowOperationWithTimeout(ctx context.Context) (Result, error) {
-- 		ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
-- 		defer cancel()  -- releases resources if slowOperation completes before timeout elapses
-- 		return slowOperation(ctx)
-- 	}

---WithTimeout
---func(context.Context, time.Duration) (context.Context, context.CancelFunc)
-- WithTimeout returns WithDeadline(parent, time.Now().Add(timeout)).
-- 
-- Canceling this context releases resources associated with it, so code should
-- call cancel as soon as the operations running in this [Context] complete:
-- 
-- 	func slowOperationWithTimeout(ctx context.Context) (Result, error) {
-- 		ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
-- 		defer cancel()  -- releases resources if slowOperation completes before timeout elapses
-- 		return slowOperation(ctx)
-- 	}
---@param parent context.Context|any "context.Context"
---@param timeout number|any "time.Duration"
---@return context.Context|any r1 "context.Context"
---@return context.CancelFunc|any r2 "context.CancelFunc"
function context.WithTimeout(parent, timeout) end


-- WithTimeoutCause behaves like [WithTimeout] but also sets the cause of the
-- returned Context when the timeout expires. The returned [CancelFunc] does
-- not set the cause.

---WithTimeoutCause
---func(context.Context, time.Duration, error) (context.Context, context.CancelFunc)
-- WithTimeoutCause behaves like [WithTimeout] but also sets the cause of the
-- returned Context when the timeout expires. The returned [CancelFunc] does
-- not set the cause.
---@param parent context.Context|any "context.Context"
---@param timeout number|any "time.Duration"
---@param cause string|nil|any "error"
---@return context.Context|any r1 "context.Context"
---@return context.CancelFunc|any r2 "context.CancelFunc"
function context.WithTimeoutCause(parent, timeout, cause) end


-- WithValue returns a derived context that points to the parent Context.
-- In the derived context, the value associated with key is val.
-- 
-- Use context Values only for request-scoped data that transits processes and
-- APIs, not for passing optional parameters to functions.
-- 
-- The provided key must be comparable and should not be of type
-- string or any other built-in type to avoid collisions between
-- packages using context. Users of WithValue should define their own
-- types for keys. To avoid allocating when assigning to an
-- interface{}, context keys often have concrete type
-- struct{}. Alternatively, exported context key variables' static
-- type should be a pointer or interface.

---WithValue
---func(context.Context, any, any) context.Context
-- WithValue returns a derived context that points to the parent Context.
-- In the derived context, the value associated with key is val.
-- 
-- Use context Values only for request-scoped data that transits processes and
-- APIs, not for passing optional parameters to functions.
-- 
-- The provided key must be comparable and should not be of type
-- string or any other built-in type to avoid collisions between
-- packages using context. Users of WithValue should define their own
-- types for keys. To avoid allocating when assigning to an
-- interface{}, context keys often have concrete type
-- struct{}. Alternatively, exported context key variables' static
-- type should be a pointer or interface.
---@param parent context.Context|any "context.Context"
---@param key any|any "any"
---@param val any|any "any"
---@return context.Context|any r1 "context.Context"
function context.WithValue(parent, key, val) end


-- WithoutCancel returns a derived context that points to the parent context
-- and is not canceled when parent is canceled.
-- The returned context returns no Deadline or Err, and its Done channel is nil.
-- Calling [Cause] on the returned context returns nil.

---WithoutCancel
---func(context.Context) context.Context
-- WithoutCancel returns a derived context that points to the parent context
-- and is not canceled when parent is canceled.
-- The returned context returns no Deadline or Err, and its Done channel is nil.
-- Calling [Cause] on the returned context returns nil.
---@param parent context.Context|any "context.Context"
---@return context.Context|any r1 "context.Context"
function context.WithoutCancel(parent) end


---Canceled
---error
-- Canceled is the error returned by [Context.Err] when the context is canceled
-- for some reason other than its deadline passing.
---@type string|nil|any
context.Canceled = nil

---DeadlineExceeded
---error
-- DeadlineExceeded is the error returned by [Context.Err] when the context is canceled
-- due to its deadline passing.
---@type string|nil|any
context.DeadlineExceeded = nil


return context