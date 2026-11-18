---
chunk_id: structured-logging-with-slog-the-go-programming-language-01
order: 1
word_count: 932
status: pending
---

## Structured Logging with slog

The new `log/slog` package in Go 1.21 brings structured logging to the standard library. Structured logs use key-value pairs so they can be parsed, filtered, searched, and analyzed quickly and reliably. For servers, logging is an important way for developers to observe the detailed behavior of the system, and often the first place they go to debug it. Logs therefore tend to be voluminous, and the ability to search and filter them quickly is essential.

The standard library has had a logging package, `log`, since Go’s initial release over a decade ago. Over time, we’ve learned that structured logging is important to Go programmers. It has consistently ranked high in our annual survey, and many packages in the Go ecosystem provide it. Some of these are quite popular: one of the first structured logging packages for Go, [logrus](https://pkg.go.dev/github.com/sirupsen/logrus), is used in over 100,000 other packages.

With many structured logging packages to choose from, large programs will often end up including more than one through their dependencies. The main program might have to configure each of these logging packages so that the log output is consistent: it all goes to the same place, in the same format. By including structured logging in the standard library, we can provide a common framework that all the other structured logging packages can share.

## A tour of slog

Here is the simplest program that uses `slog`:

```markdown
package main

import "log/slog"

func main() {
    slog.Info("hello, world")
}
```

As of this writing, it prints:

```markdown
2023/08/04 16:09:19 INFO hello, world
```

The `Info` function prints a message at the Info log level using the default logger, which in this case is the default logger from the `log` package—the same logger you get when you write `log.Printf`. That explains why the output looks so similar: only the “INFO” is new. Out of the box, `slog` and the original `log` package work together to make it easy to get started.

Besides `Info`, there are functions for three other levels— `Debug`, `Warn`, and `Error` —as well as a more general `Log` function that takes the level as an argument. In `slog`, levels are just integers, so you aren’t limited to the four named levels. For example, `Info` is zero and `Warn` is 4, so if your logging system has a level in between those, you can use 2 for it.

Unlike with the `log` package, we can easily add key-value pairs to our output by writing them after the message:

```markdown
slog.Info("hello, world", "user", os.Getenv("USER"))
```

The output now looks like this:

```markdown
2023/08/04 16:27:19 INFO hello, world user=jba
```

As we mentioned, `slog` ’s top-level functions use the default logger. We can get this logger explicitly, and call its methods:

```markdown
logger := slog.Default()
logger.Info("hello, world", "user", os.Getenv("USER"))
```

Every top-level function corresponds to a method on a `slog.Logger`. The output is the same as before.

Initially, slog’s output goes through the default `log.Logger`, producing the output we’ve seen above. We can change the output by changing the *handler* used by the logger. `slog` comes with two built-in handlers. A `TextHandler` emits all log information in the form `key=value`. This program creates a new logger using a `TextHandler` and makes the same call to the `Info` method:

```markdown
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
logger.Info("hello, world", "user", os.Getenv("USER"))
```

Now the output looks like this:

```markdown
time=2023-08-04T16:56:03.786-04:00 level=INFO msg="hello, world" user=jba
```

Everything has been turned into a key-value pair, with strings quoted as needed to preserve structure.

For JSON output, install the built-in `JSONHandler` instead:

```markdown
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("hello, world", "user", os.Getenv("USER"))
```

Now our output is a sequence of JSON objects, one per logging call:

```markdown
{"time":"2023-08-04T16:58:02.939245411-04:00","level":"INFO","msg":"hello, world","user":"jba"}
```

You are not limited to the built-in handlers. Anyone can write a handler by implementing the `slog.Handler` interface. A handler can generate output in a particular format, or it can wrap another handler to add functionality. One of the [examples](https://pkg.go.dev/log/slog@master#example-Handler-LevelHandler) in the `slog` documentation shows how to write a wrapping handler that changes the minimum level at which log messages will be displayed.

The alternating key-value syntax for attributes that we’ve been using so far is convenient, but for frequently executed log statements it may be more efficient to use the `Attr` type and call the `LogAttrs` method. These work together to minimize memory allocations. There are functions for building `Attr` s out of strings, numbers, and other common types. This call to `LogAttrs` produces the same output as above, but does it faster:

```markdown
slog.LogAttrs(context.Background(), slog.LevelInfo, "hello, world",
    slog.String("user", os.Getenv("USER")))
```

There is a lot more to `slog`:

- As the call to `LogAttrs` shows, you can pass a `context.Context` to some log functions so a handler can extract context information like trace IDs. (Canceling the context does not prevent the log entry from being written.)
- You can call `Logger.With` to add attributes to a logger that will appear in all of its output, effectively factoring out the common parts of several log statements. This is not only convenient, but it can also help performance, as discussed below.
- Attributes can be combined into groups. This can add more structure to your log output and can help to disambiguate keys that would otherwise be identical.
- You can control how a value appears in the logs by providing its type with a `LogValue` method. That can be used to [log the fields of a struct as a group](https://pkg.go.dev/log/slog@master#example-LogValuer-Group) or [redact sensitive data](https://pkg.go.dev/log/slog@master#example-LogValuer-Secret), among other things.

The best place to learn about all of `slog` is the [package documentation](https://pkg.go.dev/log/slog).

## Performance