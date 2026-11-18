declare module "turndown-plugin-gfm" {
  const gfm: {
    gfm: import("turndown").default.Plugin
    tables: import("turndown").default.Plugin
    strikethrough: import("turndown").default.Plugin
    taskListItems: import("turndown").default.Plugin
  }
  export = gfm
}
