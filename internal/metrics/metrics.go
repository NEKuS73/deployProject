package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	Registry         *prometheus.Registry
	Evaluations      *prometheus.CounterVec
	EvalDuration     *prometheus.HistogramVec
	ValidationErrors prometheus.Counter
	FlagsCreated     prometheus.Counter
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		Registry: reg,
		Evaluations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "flag_evaluations_total",
			Help: "Total flag evaluations by flag name and result.",
		}, []string{"flag", "result"}),
		EvalDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "flag_evaluation_duration_seconds",
			Help:    "Duration of flag evaluation in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"flag"}),
		ValidationErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "flag_validation_errors_total",
			Help: "Number of validation errors.",
		}),
		FlagsCreated: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "flags_created_total",
			Help: "Number of flag create/update operations.",
		}),
	}
	reg.MustRegister(m.Evaluations, m.EvalDuration, m.ValidationErrors, m.FlagsCreated)
	return m
}
