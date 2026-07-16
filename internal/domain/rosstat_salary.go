package domain

import "time"

type RosstatSalaryValue struct {
	Period        Period
	Value         Money
	SourceFileURL string
	FileHash      string
	FetchedAt     time.Time
}