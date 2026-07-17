package observability

// Histogram is a typed wrapper around an OTel Float64Histogram.
//
// TODO: implement using otel.Meter.Float64Histogram with sensible buckets.
type Histogram struct{ name string }

// Counter is a typed wrapper around an OTel Int64Counter.
//
// TODO: implement using otel.Meter.Int64Counter.
type Counter struct{ name string }

// NewHistogram creates a Histogram with the given name and unit.
//
// TODO: forward to Meter.Float64Histogram.
func (m *Meter) NewHistogram(name, unit string) *Histogram {
	return &Histogram{name: name + unit}
}

// NewCounter creates a Counter with the given name.
//
// TODO: forward to Meter.Int64Counter.
func (m *Meter) NewCounter(name string) *Counter {
	return &Counter{name: name}
}
