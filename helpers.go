package main

// Small formatting and reactive binding helpers the pages share.

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func itoa(n int) string { return fmt.Sprint(n) }

// bindSignal creates a reactive Signal synchronized with *ptr: user edits
// write back to *ptr (and call onChange if provided), while rev updates pull
// external writes into the signal without recreating the owning widget.
func bindSignal[T comparable](rev *ui.Signal[int], ptr *T, onChange ...func(T)) *ui.Signal[T] {
	sig := ui.NewSignal(*ptr)
	if rev != nil {
		ui.Watch(rev.Get, func(_, _ int) {
			if v := *ptr; sig.Peek() != v {
				sig.Set(v)
			}
		})
	}
	ui.Watch(func() T { return sig.Get() }, func(v, _ T) {
		*ptr = v
		for _, fn := range onChange {
			if fn != nil {
				fn(v)
			}
		}
	})
	return sig
}
