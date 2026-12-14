// SPDX-License-Identifier: GPL-3.0-only
package main

import "math"

// Dead zones (TZ 5.1 "Controller Passthrough / Deadzone"). The guest chooses
// them; the same rules run in Go (native channel, SDL3) and in input8.js
// (panel path, keyboard and browser gamepads), so both paths feel the same.
// Defaults reproduce the fixed behaviour of 8.x: 10 % per axis, no trigger zone.

type zoneShape uint8

const (
	zoneAxial        zoneShape = iota // each axis separately, as before 9.3
	zoneRadial                        // the stick's distance from the centre
	zoneRadialScaled                  // radial, then rescaled so motion starts at 0
)

type deadZone struct {
	Stick   *float64 `json:"stick"`   // 0..0.3 of full deflection
	Trigger *float64 `json:"trigger"` // 0..0.3 of full travel
	Shape   string   `json:"shape"`   // "axial", "radial", "scaled"
}

type zoneConfig struct {
	stick, trigger float64
	shape          zoneShape
}

var defaultZone = zoneConfig{stick: 0.1}

// config validates what the panel sent; nil or out-of-range values fall back to defaults.
func (z *deadZone) config() zoneConfig {
	if z == nil {
		return defaultZone
	}
	c := defaultZone
	if z.Stick != nil && *z.Stick >= 0 && *z.Stick <= 0.3 {
		c.stick = *z.Stick
	}
	if z.Trigger != nil && *z.Trigger >= 0 && *z.Trigger <= 0.3 {
		c.trigger = *z.Trigger
	}
	switch z.Shape {
	case "radial":
		c.shape = zoneRadial
	case "scaled":
		c.shape = zoneRadialScaled
	}
	return c
}

// stick applies the dead zone to one stick, x and y in -1..1.
func (c zoneConfig) stickXY(x, y float64) (float64, float64) {
	d := c.stick
	switch c.shape {
	case zoneRadial, zoneRadialScaled:
		m := math.Hypot(x, y)
		if m < d || m == 0 {
			return 0, 0
		}
		if c.shape == zoneRadialScaled && d > 0 {
			k := math.Min(1, (m-d)/(1-d)) / m
			x, y = x*k, y*k
		}
		return x, y
	}
	if x > -d && x < d {
		x = 0
	}
	if y > -d && y < d {
		y = 0
	}
	return x, y
}

// triggerValue applies the trigger dead zone, v in 0..1.
func (c zoneConfig) triggerValue(v float64) float64 {
	if v < c.trigger {
		return 0
	}
	return v
}
