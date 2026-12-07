package ui

import "github.com/x-thooh/thooh-admin/pkg/plugin"

func init() {
	plugin.Register(plugin.Manifest{
		Name:    "ui",
		Kind:    plugin.KindBuild,
		Init:    Init,
		Migrate: nil,
	})
}
