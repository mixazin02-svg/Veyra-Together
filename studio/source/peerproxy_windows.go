// SPDX-License-Identifier: GPL-3.0-only
package main

import "golang.org/x/sys/windows/registry"

func init() {
	systemProxy = func() string {
		k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
		if err != nil {
			return ""
		}
		defer k.Close()
		if on, _, err := k.GetIntegerValue("ProxyEnable"); err != nil || on == 0 {
			return ""
		}
		v, _, err := k.GetStringValue("ProxyServer")
		if err != nil {
			return ""
		}
		return v
	}
}
