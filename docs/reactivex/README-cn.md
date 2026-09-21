# `typed/reactivex` — Typed

强类型、显式订阅、按需推送、可配置背压的异步事件流。本包与 [`collections`](../collections/README-cn.md) 的 `Stream` 无关：`Stream` 是同步单消费，`reactivex` 处理订阅生命周期、异步输入与多播。

需要 Go 1.27+（`Flowable.Map[R]` / `Flowable.Scan[R]` 等方法自带类型参数）。

> **Typed** 工具集的一部分。Looking for the English version? See [README.md](./README.md)。

## 目录

- [包导入](#包导入)
- [核心类型](#核心类型)
  - [`Flowable[T]`](#flowablet)
  - [`Publisher[T]`](#publishert)
  - [`Subscriber[T]`](#subscribert)
  - [`Subscription`](#subscription)
- [订阅与消费](#订阅与消费)
- [源](#源)
- [算子](#算子)
- [背压](#背压)
  - [`OverflowStrategy`](#overflowstrategy)
  - [`BackpressureOption`](#backpressureoption)
- [`Subject[T]`](#subjectt)
- [`Single[T]`](#singlet)
- [`Maybe[T]`](#maybet)
- [类型转换](#类型转换)
- [例子](#例子)
- [与其他包的关系](#与其他包的关系)

## 包导入

```go
import "github.com/qianwj/typed/reactivex"
```

`Single` 和 `Maybe` 的阻塞消费返回 `adt` 子包里的值类型 —— `Single` 是 `result.Result[T]`,`Maybe` 是 `result.Result[option.Option[T]]`。本模块因此依赖 `adt/result` 和 `adt/option`。

## 核心类型

### `Flowable[T]`

`Flowable[T]` 是具体类型而不是接口 —— 这样转换算子（`Map[R]`、`Scan[R]` 等）可以在自己的方法上声明结果类型 `R`，这些方法级类型参数不能声明在 `Publisher` 接口的方法上。

`Flowable`、`Single`、`Maybe` 均使用值接收器。Flowable 是不可变的管道描述：复制后共享源函数及其捕获的资源，每次订阅独立创建算子状态。Single/Maybe 的副本则共享同一次执行和缓存终态。复制这些句柄都不会启动消费。

`Flowable` 的零值没有源、不能订阅。构造必须用 `Just` / `FromSlice` / `FromChannel` / `FromSeq` / `Create` / `Interval` 等。

```go
var _ reactivex.Publisher[int] = reactivex.Flowable[int]{}
```

### `Publisher[T]`

只关心"能否订阅"的窄接口。`Flowable[T]` 和 `Subject[T]` 都实现了它。组件只消费通知时用 `Publisher`；构建流式算子链用 `Flowable`。

```go
type Publisher[T any] interface {
    Subscribe(ctx context.Context, sub Subscriber[T]) Subscription
}
```

### `Subscriber[T]`

```go
type Subscriber[T any] interface {
    OnSubscribe(Subscription)
    OnNext(T)
    OnError(error)
    OnComplete()
}
```

- `OnSubscribe` 必须在值传递之前拿到 handle；可以同步调 `Request` / `Cancel`。
- `OnError` / `OnComplete` 不消耗 demand —— 它们是终止信号，不是数据项。
- 回调可能在生产者 goroutine 上被调用，**不要**依赖具体线程；多个订阅共享状态时自己加锁。
- **回调 panic 不会被转成 `OnError`**。

### `Subscription`

```go
type Subscription interface {
    Request(n uint64)   // 累加需求；n==0 不动；上界 uint64 最大
    Cancel()            // 幂等；不等回调返回，也不强制打断用户代码
    Done() <-chan struct{} // 取消或终止时关闭
}
```

`Done` 是**生命周期信号**，不是"所有派生工作已完成"的 join。

## 订阅与消费

| 方法 | 用途 |
|---|---|
| `Subscribe(ctx, sub) Subscription` | 设置订阅，通过 `OnSubscribe` 提供句柄并返回该句柄。回调的执行位置由源决定，不自动申请需求。 |
| `ForEach(ctx, onNext, onError, onComplete) Subscription` | 注册回调并申请 `^uint64(0)` 需求；任意回调可为 `nil`；**不等待终止**。 |
| `ToSlice(ctx) ([]T, error)` | 等待完成、错误或 context 取消。返回已收集的值及错误；失败或取消时保留此前收到的部分值。 |

`ForEach` / `ToSlice` 会申请最大需求；需要控制发送数量时，用 `Subscribe` 自己调用 `Request`。`ToSlice` 需要有限源，正常空完成时返回非 nil 的空切片。

包级 `Collect` 保持阻塞签名：

```go
func Collect[T, R any](ctx context.Context, source Flowable[T], initial R, f func(R, T) R) (R, error)
```

它先调用 `ToSlice`，再将收集到的值折叠到 `initial`。失败时返回 `initial` 和错误，不调用 `f`，也不折叠部分结果。需要边消费边聚合并得到 Single 时，可用 `Reduce(...).FirstOrError(ctx)`，见[类型转换](#类型转换)。

## 源

```go
func Just[T any](values ...T) Flowable[T]
func FromSlice[T any](values []T) Flowable[T]
func FromChannel[T any](ch <-chan T) Flowable[T]
func FromChannelWithOptions[T any](ch <-chan T, opts ...BackpressureOption) Flowable[T]
func FromSeq[T any](seq iter.Seq[T]) Flowable[T]
func Create[T any](run func(ctx context.Context, emit func(T) bool, complete func())) Flowable[T]
func Interval(ctx context.Context, period time.Duration) Flowable[uint64]
```

| 源 | 关键性质 |
|---|---|
| `Just(vs...)` | 委托给 `FromSlice(vs...)`；每次订阅从第一个值开始。 |
| `FromSlice(vs)` | 每次订阅一个生产者 goroutine；**共享 `vs` 的底层数组**（不复制），并发修改需调用方保证。慢回调会拖慢源。 |
| `FromChannel(ch)` | 等价 `FromChannelWithOptions(ch)`：默认阻塞、不设缓冲队列。多个订阅**竞争**消费同一条 `ch`（要广播请用 `Subject`）。不负责关闭 `ch`。 |
| `FromChannelWithOptions(ch, opts...)` | 每个订阅独立队列；同一 `ch` 仍然被多个订阅竞争。关闭 `ch` 会让该订阅在排空后正常完成，排空仍需要需求。 |
| `FromSeq(seq)` | 每次订阅调一次 `seq`；`seq` 的可重入性由调用方负责。`emit` 返回 `false` 停止迭代。 |
| `Create(run)` | 通用源；`emit` 等待 demand，`complete` 至多一次。 |
| `Interval(ctx, period)` | 每订阅一个 ticker，从 0 开始发计数器；**第一个值在第一个 tick 之后**；`period <= 0` 时 `time.NewTicker` panic。`ctx` 参数当前未使用，订阅时的 `ctx` 才控制循环。 |

> 不存在 `Empty` / `Error` / `Never` / `Merge` / `Concat` / `Debounce` / `Throttle` / `Sample` 源或算子。

## 算子

| 算子 | 签名 | 语义 |
|---|---|---|
| `Map[R]` | `Map[R any](f func(context.Context, T) (R, error)) Flowable[R]` | 每次 `OnNext` 调 `f`；`f` 返回 error 时以 `OnError(err)` 终止并取消上游。`f` 接收订阅的 `context`，与切片风格的 `collections` 不同。 |
| `Filter` | `Filter(predicate func(T) bool) Flowable[T]` | 谓词为 `false` 时跳过。 |
| `Take` | `Take(n uint64) Flowable[T]` | 取前 `n` 个。 |
| `Skip` | `Skip(n uint64) Flowable[T]` | 跳过头 `n` 个。 |
| `Scan[R]` | `Scan[R any](initial R, f func(R, T) R) Flowable[R]` | 每一步发累加器；初始值在收到第一个值之前**不**发。 |
| `Reduce` | `Reduce(f func(T, T) T) Flowable[T]` | 将有限源折叠为一个值；首次正需求会申请全部上游输入。空流直接完成，不补发值。 |

`Map` / `Filter` / `Take` / `Skip` / `Scan` / `Reduce` 都是**包装型**算子 —— 它们用下游 `Subscriber` 包一层，**不**自己开 goroutine、**不**自带队列。

## 背压

需求和缓冲区是**两件不同的事**：

- `Subscription.Request(n)` —— 解锁 `n` 个值，让生产者可以继续送。
- `Subject` / 通道源上的 `WithBuffer` / `WithOverflow` —— 限制在异步边界上"已到但未投递"的最大挂起值数。

### `OverflowStrategy`

```go
type OverflowStrategy uint8

const (
    OverflowBlock       OverflowStrategy = iota // 等需求或缓冲位
    OverflowDropLatest                            // 丢新值，保留旧值
    OverflowDropOldest                            // 丢最旧，留新值；需要 WithBuffer > 0
    OverflowKeepLatest                            // 永远只留 1 个最新值，WithBuffer 被忽略
    OverflowError                                 // 终止该订阅并发 ErrBackpressureOverflow
)
```

```go
var ErrBackpressureOverflow = errors.New("reactivex: backpressure buffer overflow")
```

`OverflowError` 只影响**这一个订阅**，`Subject` 与同辈订阅继续。

### `BackpressureOption`

```go
type BackpressureOption func(*backpressureConfig)

func WithBuffer(size int) BackpressureOption   // 默认 0；负数 panic
func WithOverflow(strategy OverflowStrategy) BackpressureOption
```

- 选项按顺序生效，后写的覆盖先写的；`nil` 跳过。
- `OverflowKeepLatest` 永远使用 1 个挂起位，与 `WithBuffer` 无关。
- `OverflowDropOldest` 与 `WithBuffer(0)` 组合会在构造时 panic。

```go
subject := reactivex.NewSubject[int](
    reactivex.WithBuffer(128),
    reactivex.WithOverflow(reactivex.OverflowDropOldest),
)
```

## `Subject[T]`

热多播发布者 + 订阅者。每个订阅独立需求、独立缓冲（构造时配置），**不**回放 —— 没有订阅者时 `OnNext` 丢弃，新订阅只参与之后的发布；终止状态被保留，迟到订阅直接收到终止通知。

默认无缓冲阻塞模式：有需求时同步调回调；缓冲或非阻塞策略异步派发，但单订阅内仍串行；订阅之间可能并发。

```go
func NewSubject[T any](options ...BackpressureOption) *Subject[T]
func (s *Subject[T]) Subscribe(ctx context.Context, out Subscriber[T]) Subscription
func (s *Subject[T]) ForEach(ctx context.Context, onNext func(T), onError func(error), onComplete func()) Subscription
```

`Subject` 也实现 `Subscriber[T]`，可作为另一个流的桥：

```go
func (s *Subject[T]) OnSubscribe(sub Subscription)
func (s *Subject[T]) OnNext(v T)
func (s *Subject[T]) OnError(err error)
func (s *Subject[T]) OnComplete()
```

> `OnSubscribe` 当前**不**自动向上游 `Request`；下游需求也不会被自动汇总到上游。用 `Subject` 当 `Subscriber` 时，记得自己 `Request`。

## `Single[T]`

`Single` 使用值接收器，构造函数和组合操作均返回值。复制后的句柄通过内部状态共享同一次执行和缓存结果，复制不会启动源。零值不可用，请通过 `NewSingle` 或 Flowable 的转换方法创建。

`Single` 以一个值或一个错误结束。生产者最多执行一次，多次等待共享同一个结果。

```go
func NewSingle[T any](fn func() result.Result[T]) Single[T]
func (s Single[T]) Subscribe(onSuccess func(T), onError func(error)) Subscription
func (s Single[T]) Done() bool
func (s Single[T]) Map[R any](f func(T) R) Single[R]
func (s Single[T]) FlatMap[R any](f func(T) Single[R]) Single[R]
func (s Single[T]) Zip[U, R any](other Single[U], combine func(T, U) R) Single[R]
func (s Single[T]) AndThen[R any](next Single[R]) Single[R]
func (s Single[T]) Await() result.Result[T]
func (s Single[T]) AwaitWithContext(ctx context.Context) result.Result[T]
```

生产者和 `Await` 均返回 `Result[T]`：成功为 `Success(value)`，失败为 `Failure[T](err)`。适配已有的 `(T, error)` 函数时，可以在生产者闭包中返回 `result.Wrap(loadConfig())`。可以直接调用 Result 的 `Map`、`OrElse` 等方法，也可以通过 `single.Await().Unwrap()` 转成 `(T, error)`。

`AwaitWithContext` 在等待取消或超时时返回 `Failure(ctx.Err())`。已完成的结果优先于 context 的取消状态；尚未完成时，已取消的 context 会阻止生产者启动。取消等待不会停止已运行的生产者，也不会覆盖其最终结果。

`Subscribe` 不等待用户代码执行，源已完成时也会异步交付缓存结果。订阅的 `Done()` 在回调返回或订阅取消时关闭。`Cancel` 会阻止尚未开始交付的回调，但不会停止共享生产者或打断执行中的回调。`Single.Done()` 和 `Await` 只等待终态，不等待订阅回调结束。

组合保持惰性，通过完成回调连接计算，不在算子内部调用 `Await`，也不为每一层保留等待的 goroutine。消费从异步入口启动，各生产者按需在自己的 goroutine 中执行一次。转换函数和待通知的订阅回调在完成结果的 goroutine 上、内部锁之外执行；完成后的新订阅则异步通知。慢转换或回调会延迟同一 goroutine 上的后续通知，因此不应同步等待依赖这些通知的计算。

`Zip` 先观察左侧，左侧成功后才启动右侧；左侧失败会跳过右侧。

## `Maybe[T]`

`Maybe` 使用值接收器，构造函数和组合操作均返回值。复制后的句柄通过内部状态共享同一次执行和缓存结果，复制不会启动源。零值不可用，请通过 `NewMaybe` 或 Flowable 的转换方法创建。

`Maybe` 在 Single 的基础上增加“正常完成但没有值”的状态。生产者返回 `Result[Option[T]]`，外层区分成功和失败，内层区分有值和空完成。

```go
func NewMaybe[T any](fn func() result.Result[option.Option[T]]) Maybe[T]
func (m Maybe[T]) Subscribe(onSuccess func(T), onComplete func(), onError func(error)) Subscription
func (m Maybe[T]) Done() bool
func (m Maybe[T]) Map[R any](f func(T) R) Maybe[R]
func (m Maybe[T]) FlatMap[R any](f func(T) Maybe[R]) Maybe[R]
func (m Maybe[T]) Zip[U, R any](other Maybe[U], combine func(T, U) R) Maybe[R]
func (m Maybe[T]) AndThen[R any](next Maybe[R]) Maybe[R]
func (m Maybe[T]) Await() result.Result[option.Option[T]]
func (m Maybe[T]) AwaitWithContext(ctx context.Context) result.Result[option.Option[T]]
```

外层 Result 表示成功或失败，内层 Option 表示成功完成后有没有值：

| 结果 | Await 返回值 |
| --- | --- |
| `OnSuccess(value)` | `Success(Of(value))` |
| `OnComplete()` | `Success(Empty[T]())` |
| `OnError(err)` | `Failure[Option[T]](err)` |
| 等待取消或超时 | `Failure[Option[T]](ctx.Err())` |

使用 `Success(Of(value))` 时，`0` 或 nil 仍表示有值。context 和已完成结果的优先级与 Single 相同。

```go
value, err := reactivex.NewMaybe(func() result.Result[option.Option[string]] {
    return result.Success(option.Empty[string]())
}).Await().Unwrap()
if err != nil {
    return err
}
name := value.OrElse("匿名") // 空完成时使用默认值
```

`Map`、`FlatMap`、`Zip`、`AndThen` 会传播空完成和错误，只有有值分支才执行对应转换或后续源。

执行和订阅取消规则与 Single 相同。Maybe 同样通过完成回调组合计算，空完成不需要占用等待的 goroutine。`Zip` 左侧为空或失败时，会跳过右侧。

## 类型转换

```go
func (s Single[T]) ToFlowable() Flowable[T]
func (m Maybe[T]) ToFlowable() Flowable[T]
func (o Flowable[T]) FirstElement(ctx context.Context) Maybe[T]
func (o Flowable[T]) FirstOrError(ctx context.Context) Single[T]
```

| 方法 | 返回类型 | 语义 |
| --- | --- | --- |
| `single.ToFlowable()` | `Flowable[T]` | 发出 Single 的值后完成；失败时传播错误。 |
| `maybe.ToFlowable()` | `Flowable[T]` | 发出已有值或正常空完成；失败时传播错误。 |
| `flow.FirstElement(ctx)` | `Maybe[T]` | 取首元素，空流正常完成。 |
| `flow.FirstOrError(ctx)` | `Single[T]` | 取首元素，空流返回 `ErrNoElements`。 |

转换都是惰性的。`ToFlowable` 的多个订阅共享原始计算和缓存，但各自独立管理需求与取消。每个订阅最多保存一个待发送值，直到 `Request` 提供需求。空完成和错误不需要需求；已有的零值和 nil 值仍会作为元素发送。取消转换后的流订阅，不会停止原始 Single 或 Maybe 的计算。

`FirstElement` 和 `FirstOrError` 在返回的容器首次被消费时订阅一次，并缓存结果。它们请求一个输出值，收到首元素后立即取消上游，不等待源完成，也不检查是否还有其他元素。首元素之前的错误原样传播。传入的 `ctx` 控制共享的上游订阅，取消时容器以 `Failure(ctx.Err())` 结束；单次 `AwaitWithContext` 的取消只停止该次等待。源 context 为 nil 时使用 `context.Background()`。

```go
first := reactivex.Just(3, 5).FirstElement(ctx) // Maybe[int]
value, err := first.Await().Unwrap()          // Option[int], error

required := reactivex.Just[int]().FirstOrError(ctx)
missing := errors.Is(required.Await().Error(), reactivex.ErrNoElements)

total := reactivex.Just(1, 2, 3).
    Reduce(func(sum, value int) int { return sum + value }).
    FirstOrError(ctx) // Single[int]，成功值为 6
```

`Reduce` 会把“请求一个聚合结果”转换为对上游全部输入的需求，因此可以衔接这两个首元素转换；它仍需要有限源才能完成。现有 `ToSlice(ctx)` 和包级 `Collect` 保留原来的阻塞返回类型。

## 例子

```go
// 冷的有限流
values, err := reactivex.Just(1, 2, 3, 4).
    Filter(func(v int) bool { return v%2 == 0 }).
    ToSlice(ctx)
// err == nil 时 values == []int{2, 4}
```

```go
// 异步 channel 源，缓冲 + 丢最旧
src := reactivex.FromChannelWithOptions(ch,
    reactivex.WithBuffer(64),
    reactivex.WithOverflow(reactivex.OverflowDropOldest),
)
sub := src.ForEach(ctx,
    func(v int) { consume(v) },
    func(err error) { log.Println(err) },
    nil,
)
<-sub.Done()
```

```go
// 热多播
subj := reactivex.NewSubject[string]()
sub := subj.ForEach(ctx, onMsg, onErr, onDone)
go func() {
    defer subj.OnComplete()
    for _, v := range source {
        subj.OnNext(v)
    }
}()
<-sub.Done() // 先订阅再发布，避免订阅前的值被丢弃。
```

## 与其他包的关系

- 同步、单次消费请用 [`collections`](../collections/README-cn.md) 的 `Stream`。
- [`adt`](../adt/README-cn.md) 提供 `Result[T]` 和 `Option[T]`。Single 的生产者和 Await 返回 `Result[T]`；Maybe 使用 `Result[Option[T]]` 区分空完成与失败。
