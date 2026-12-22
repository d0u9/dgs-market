package market

import "time"

// What the page receives. An item is stale once its FreshUntil has passed: the
// source should have had something newer by then. Nil means that the source does
// not say, and the item never becomes stale. FreshUntil itself is not sent: a
// source renews it while nothing else changes.

type items[T any] struct {
	Items []T `json:"items"`
}

type quoteView struct {
	Quote
	Stale bool `json:"stale"`
}

type lineView struct {
	Line
	Stale bool `json:"stale"`
}

type barsView struct {
	Items []Bar `json:"items"`
	Stale bool  `json:"stale"`
}

// clock judges freshness at one time, and notes when that judgement changes.
type clock struct {
	now  time.Time
	next *time.Time
}

func (c *clock) stale(until *time.Time) bool {
	if until == nil {
		return false
	}
	if !c.now.Before(*until) {
		return true
	}
	if c.next == nil || until.Before(*c.next) {
		c.next = until
	}
	return false
}

// At returns what the page is told at the given time, and when that changes
// next; nil for never.
func (q Quotes) At(now time.Time) (any, *time.Time) {
	c, out := clock{now: now}, make([]quoteView, len(q.items))
	for i, item := range q.items {
		out[i] = quoteView{item, c.stale(item.FreshUntil)}
	}
	return items[quoteView]{out}, c.next
}

// At is as for Quotes.
func (l Lines) At(now time.Time) (any, *time.Time) {
	c, out := clock{now: now}, make([]lineView, len(l.items))
	for i, item := range l.items {
		out[i] = lineView{item, c.stale(item.FreshUntil)}
	}
	return items[lineView]{out}, c.next
}

// At is as for Quotes.
func (b Bars) At(now time.Time) (any, *time.Time) {
	c := clock{now: now}
	stale := c.stale(b.freshUntil)
	return barsView{b.items, stale}, c.next
}
