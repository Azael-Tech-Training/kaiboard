---
chunk_id: structured-logging-with-slog-the-go-programming-language-02
order: 2
word_count: 939
status: pending
---

We wanted `slog` to be fast. For large-scale performance gains, we designed [the `Handler` interface](https://pkg.go.dev/log/slog#Handler) to provide optimization opportunities. The `Enabled` method is called at the beginning of every log event, giving the handler a chance to drop unwanted log events quickly. The `WithAttrs` and `WithGroup` methods let the handler format attributes added by `Logger.With` once, rather than at each logging call. This pre-formatting can provide a significant speedup when large attributes, like an `http.Request`, are added to a `Logger` and then used in many logging calls.

To inform our performance optimization work, we investigated typical patterns of logging in existing open-source projects. We found that over 95% of calls to logging methods pass five or fewer attributes. We also categorized the types of attributes, finding that a handful of common types accounted for the majority. We then wrote benchmarks that captured the common cases, and used them as a guide to see where the time went. The greatest gains came from paying careful attention to memory allocation.

## The design process

The `slog` package is one of the largest additions to the standard library since Go 1 was released in 2012. We wanted to take our time designing it, and we knew that community feedback would be essential.

By April 2022, we had gathered enough data to demonstrate the importance of structured logging to the Go community. The Go team decided to explore adding it to the standard library.

We began by looking at how the existing structured logging packages were designed. We also took advantage of the large collection of open-source Go code stored on the Go module proxy to learn how these packages were actually used. Our first design was informed by this research as well as Go’s spirit of simplicity. We wanted an API that is light on the page and easy to understand, without sacrificing performance.

It was never a goal to replace existing third-party logging packages. They are all good at what they do, and replacing existing code that works well is rarely a good use of a developer’s time. We divided the API into a frontend, `Logger`, that calls a backend interface, `Handler`. That way, existing logging packages can talk to a common backend, so the packages that use them can interoperate without having to be rewritten. Handlers are written or in progress for many common logging packages, including [Zap](https://github.com/uber-go/zap/tree/master/exp/zapslog), [logr](https://github.com/go-logr/logr/pull/196) and [hclog](https://github.com/evanphx/go-hclog-slog).

We shared our initial design within the Go team and other developers who had extensive logging experience. We made alterations based on their feedback, and by August of 2022 we felt we had a workable design. On August 29, we made our [experimental implementation](https://github.com/golang/exp/tree/master/slog) public and began a [GitHub discussion](https://github.com/golang/go/discussions/54763) to hear what the community had to say. The response was enthusiastic and largely positive. Thanks to insightful comments from the designers and users of other structured logging packages, we made several changes and added a few features, like groups and the `LogValuer` interface. We changed the mapping from log levels to integers twice.

After two months and about 300 comments, we felt we were ready for an actual [proposal](https://go.dev/issue/56345) and accompanying [design doc](https://go.googlesource.com/proposal/+/03441cb358c7b27a8443bca839e5d7a314677ea6/design/56345-structured-logging.md). The proposal issue garnered over 800 comments and resulted in many improvements to the API and the implementation. Here are two examples of API changes, both concerning `context.Context`:

1. Originally the API supported adding loggers to a context. Many felt that this was a convenient way to plumb a logger easily through levels of code that didn’t care about it. But others felt it was smuggling in an implicit dependency, making the code harder to understand. Ultimately, we removed the feature as being too controversial.
2. We also wrestled with the related question of passing a context to logging methods, trying a number of designs. We initially resisted the standard pattern of passing the context as the first argument because we didn’t want every logging call to require a context, but ultimately created two sets of logging methods, one with a context and one without.

One change we did not make concerned the alternating key-and-value syntax for expressing attributes:

```markdown
slog.Info("message", "k1", v1, "k2", v2)
```

Many felt strongly that this was a bad idea. They found it hard to read and easy to get wrong by omitting a key or value. They preferred explicit attributes for expressing structure:

```markdown
slog.Info("message", slog.Int("k1", v1), slog.String("k2", v2))
```

But we felt that the lighter syntax was important to keeping Go easy and fun to use, especially for new Go programmers. We also knew that several Go logging packages, like `logr`, `go-kit/log` and `zap` (with its `SugaredLogger`) successfully used alternating keys and values. We added a [vet check](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/slog) to catch common mistakes, but did not change the design.

On March 15, 2023, the proposal was accepted, but there were still some minor unresolved issues. Over the next few weeks, ten additional changes were proposed and resolved. By early July, the `log/slog` package implementation was complete, along with the `testing/slogtest` package for verifying handlers and the vet check for correct usage of alternating keys and values.

And on August 8, Go 1.21 was released, and `slog` with it. We hope you find it useful, and as fun to use as it was to build.

And a big thanks to everyone who participated in the discussion and the proposal process. Your contributions improved `slog` immensely.

## Resources

The [documentation](https://pkg.go.dev/log/slog) for the `log/slog` package explains how to use it and provides several examples.

The [wiki page](https://go.dev/wiki/Resources-for-slog) has additional resources provided by the Go community, including a variety of handlers.

If you want to write a handler, consult the [handler writing guide](https://github.com/golang/example/blob/master/slog-handler-guide/README.md).