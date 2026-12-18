package services

import (
	"context"

	"go.laravel.com/db"
)

const (
	CounterEprocRequest = "eproc_request"
	CounterSLSRequest   = "sls_request"
	CounterSPHQuotation = "sph_quotation"
	CounterProcurement  = "procurement"
)

// NextSequence atomically reserves the next number of a counter.
func NextSequence(ctx context.Context, name string) (int64, error) {
	return db.SelectOne[int64](db.Writer(ctx), `
		INSERT INTO counters (name, seq) VALUES (?, 1)
		ON CONFLICT (name) DO UPDATE SET seq = counters.seq + 1
		RETURNING seq`, name)
}
