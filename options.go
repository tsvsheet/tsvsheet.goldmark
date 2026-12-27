package tsvgoldmark

import (
	"time"

	tsvsheet "github.com/tsvsheet/go-tsvsheet"
)

// ClassName is the CSS class placed on the rendered <table> element. It names a
// stylesheet hook the host controls, not untrusted cell data.
type ClassName string

// ShowSource selects whether the raw .tsvt source of a `sheet` block is emitted
// alongside the computed table in a collapsible <details> pane.
type ShowSource bool

// defaultClass is the <table> class applied when WithClass is not supplied.
const defaultClass ClassName = "tsvsheet"

// Clock returns the current instant.
type Clock func() time.Time

// config is the resolved, immutable rendering configuration a set of Options
// produces. It is copied by value into the node renderer.
type config struct {
	clock         Clock
	class         ClassName
	limits        tsvsheet.Limits
	sourceEnabled bool
}

// Option configures the extension's rendering. Options are applied in order by
// New; a later Option overrides an earlier one for the same setting.
type Option func(config) config

// WithClass sets the CSS class on the rendered <table>. The default is
// "tsvsheet". An empty class renders `class=""`, which is valid HTML.
func WithClass(name ClassName) Option {
	return func(c config) config {
		c.class = name
		return c
	}
}

// WithSource controls whether each rendered `sheet` block also emits its raw
// .tsvt source in a collapsible <details> pane after the table. The default is
// false — table only.
func WithSource(shouldShow ShowSource) Option {
	return func(c config) config {
		c.sourceEnabled = bool(shouldShow)
		return c
	}
}

// WithClock sets the clock that the date functions of a block, such as TODAY and
// NOW, read. Each block reads it once. The default is the clock of the computer;
// a fixed clock makes the output of a build reproducible.
func WithClock(clock Clock) Option {
	return func(c config) config {
		c.clock = clock
		return c
	}
}

// WithLimits sets how much one block may load and compute. A block over them
// renders the error pane, or #LIMIT! in a cell. The zero
// value and the default are tsvsheet.DefaultLimits; a host that renders the documents of strangers should
// set lower ones.
func WithLimits(limits tsvsheet.Limits) Option {
	return func(c config) config {
		c.limits = limits
		return c
	}
}

// resolve folds the options over the defaults into an immutable config.
func resolve(opts []Option) config {
	c := config{class: defaultClass, clock: time.Now}
	for _, opt := range opts {
		c = opt(c)
	}
	return c
}
