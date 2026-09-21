# Typed · 文档

> **Typed** 工具集按包组织的 API 参考和示例。
>
> [English index](./README.md) · [回到仓库 README](../README-cn.md)

每篇都按"**导入 → 设计动机 → API → 例子 → 与其他包的关系**"五段排版,可以独立读。每篇都同时提供英文 `README.md` 与中文 `README-cn.md` 两个版本。

## 目录

### 集合与同步流

- 📚 [`collections`](./collections/README-cn.md) —— `Stack` / `Queue` / `Deque` / `ArrayList` / `LinkedList` / `HashMap` / `HashSet` / `Stream`,以及 `collections.Range`。

### 响应式流与异步结果

- 📡 [`reactivex`](./reactivex/README-cn.md) —— `Flowable`、`Single`、`Maybe` 与 `Subject`；需求、背压、共享缓存结果与回调组合。
- [类型转换](./reactivex/README-cn.md#类型转换) —— `ToFlowable`、`FirstElement`、`FirstOrError` 与有限流聚合。

### 控制流

- 🔁 [`control`](./control/README-cn.md) —— `If` / `IfGet` 条件取值、`Repeat` / `RepeatE` 循环与 `control/match` 模式匹配(`Pattern[T]` + 链式 `Case` / `Type`)。

### 并发原语

- 🧵 [`concurrency`](./concurrency/README-cn.md) —— 阻塞队列、`Group`、`Semaphore`，以及复用临时对象的泛型 `Pool[T]`。

### 抽象

- 🟢 [`adt`](./adt/README-cn.md) —— `Option[T]`,可能缺席的值。
- 🟡 [`adt`](./adt/README-cn.md) —— `Result[T]`,成功 / 失败以及与 `(T, error)` 互转的桥。
- 🟰 [`utils/objects`](./utils/README-cn.md#utilsobjects) —— `IsNil` / `Equals` / `Cast` / `TryCast`(含 `Equal(T) bool` 分派与 nil/空归一化)。
- 📦 [`utils/json`](./utils/README-cn.md#utilsjson) —— `Encode` / `Decode`,基于 `encoding/json/v2` 的 `Result` 风格编解码。

## 阅读路径

- 🆕 **第一次接触 Typed** —— 从 [`collections`](./collections/README-cn.md) 看 `ArrayList` / `LinkedList` / `Stream` 的不可变 transform 风格,再到 [`adt`](./adt/README-cn.md) / [`adt`](./adt/README-cn.md) 看缺席 / 失败的表达。
- ⚡ **需要异步结果或事件流** —— 一个值或错误用 [`Single`](./reactivex/README-cn.md#singlet)，可选值用 [`Maybe`](./reactivex/README-cn.md#maybet)，按需求发送多个值用 [`Flowable`](./reactivex/README-cn.md#flowablet)，多播用 [`Subject`](./reactivex/README-cn.md#subjectt)。
- 🧭 **需要按值或类型做 dispatch** —— 跳到 [`control`](./control/README-cn.md)。
- 🚦 **需要带背压的有界生产/消费队列** —— 跳到 [`concurrency`](./concurrency/README-cn.md)。
