package config

import "github.com/lucasb-eyer/go-colorful"

func (c *Config) fillColors() {
	fill := func(dst *string, value string) {
		if *dst == "" {
			*dst = value
		}
	}
	fill(&c.DeepColor, adjust(c.MainColor, 0.98, func(l float64) float64 { return l - 0.14 }))
	fill(&c.EyeColor, adjust(c.MainColor, 0.85, func(l float64) float64 { return l * 0.33 }))
	fill(&c.LightColor, adjust(c.MainColor, 1, func(float64) float64 { return 0.97 }))
	fill(&c.ShadeColor, Shade(c.MainColor))
}

// Shade returns a darker, softer version of a color
func Shade(hex string) string {
	return adjust(hex, 0.68, func(l float64) float64 { return l * 0.78 })
}

// ShadeLight keeps near white colors from turning vivid in shadow
func ShadeLight(hex string) string {
	return adjust(hex, 0.34, func(l float64) float64 { return l * 0.82 })
}

func adjust(hex string, saturation float64, lightness func(float64) float64) string {
	col, err := colorful.Hex(hex)
	if err != nil {
		return hex
	}
	h, s, l := col.Hsl()
	return colorful.Hsl(h, s*saturation, max(0, min(1, lightness(l)))).Clamped().Hex()
}
