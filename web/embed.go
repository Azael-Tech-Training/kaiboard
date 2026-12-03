// Package web embeds the browser UI so the server binary is fully self-contained
// (no dependency on the process working directory at runtime).
package web

import "embed"

//go:embed index.html app.js styles.css
var Assets embed.FS
