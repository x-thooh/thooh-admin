package ui

import "errors"

var errNoResource = errors.New("要指定资源名：GET /api/ui/schema/<resource>")
