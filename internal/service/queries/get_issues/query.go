package getissues

import "time"

type Query struct {
	date time.Time
}

func NewQueryUnsafe(date time.Time) Query {
	return Query{
		date: date,
	}
}
