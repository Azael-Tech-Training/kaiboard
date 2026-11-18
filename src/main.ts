import { NodeHttpServer, NodeRuntime } from "@effect/platform-node"
import { SqliteClient } from "@effect/sql-sqlite-node"
import { Layer } from "effect"
import { HttpRouter } from "effect/http"
import { createServer } from "node:http"
import { config } from "./config.js"
import { Routes } from "./routes.js"
import { LiveServices } from "./services.js"
import { Store } from "./store.js"

const SqlLive = SqliteClient.layer({
  filename: config.dbPath,
  disableWAL: config.dbPath === ":memory:"
})

const StoreLive = Store.layer.pipe(Layer.provide(SqlLive))

const ServicesLive = LiveServices.pipe(Layer.provideMerge(StoreLive))

const ServerLive = HttpRouter.serve(Routes).pipe(
  Layer.provideMerge(ServicesLive),
  Layer.provide(NodeHttpServer.layer(createServer, { port: config.port }))
)

NodeRuntime.runMain(Layer.launch(ServerLive))
