package telemetry

import (
	"context"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

var (
	meter metric.Meter

	AgentConnected        metric.Int64Counter
	AgentReconnectTotal   metric.Int64Counter
	HeartbeatTotal        metric.Int64Counter
	CommandsReceivedTotal metric.Int64Counter
	CommandsCompletedTotal metric.Int64Counter
	CommandsFailedTotal    metric.Int64Counter
	MockRequestsTotal     metric.Int64Counter
	MockMatchFailuresTotal metric.Int64Counter
	TestsStartedTotal     metric.Int64Counter
	TestsCompletedTotal   metric.Int64Counter
	TestsFailedTotal      metric.Int64Counter
	AssertionsPassedTotal metric.Int64Counter
	AssertionsFailedTotal metric.Int64Counter
	
	QueuedResults   metric.Int64ObservableGauge
	ActiveTestRuns  metric.Int64ObservableGauge
	ActiveMocks     metric.Int64ObservableGauge
)

var (
	queuedResultsVal int64
	activeTestRunsVal int64
	activeMocksVal int64
)

// SetGauges updates the absolute value of the gauges
func SetGauges(queued int64, tests int64, mocks int64) {
	atomic.StoreInt64(&queuedResultsVal, queued)
	atomic.StoreInt64(&activeTestRunsVal, tests)
	atomic.StoreInt64(&activeMocksVal, mocks)
}

// InitMetrics initializes the OpenTelemetry meter provider with a Prometheus exporter.
func InitMetrics(agentName string) error {
	exporter, err := prometheus.New()
	if err != nil {
		return err
	}
	
	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName("flowtest-agent"),
		semconv.ServiceInstanceID(agentName),
	)

	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(exporter),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(provider)

	meter = provider.Meter("github.com/deeperlabs-tech/flowtest-agent")

	AgentConnected, _ = meter.Int64Counter("agent_connected")
	AgentReconnectTotal, _ = meter.Int64Counter("agent_reconnect_total")
	HeartbeatTotal, _ = meter.Int64Counter("heartbeat_total")
	CommandsReceivedTotal, _ = meter.Int64Counter("commands_received_total")
	CommandsCompletedTotal, _ = meter.Int64Counter("commands_completed_total")
	CommandsFailedTotal, _ = meter.Int64Counter("commands_failed_total")
	MockRequestsTotal, _ = meter.Int64Counter("mock_requests_total")
	MockMatchFailuresTotal, _ = meter.Int64Counter("mock_match_failures_total")
	TestsStartedTotal, _ = meter.Int64Counter("tests_started_total")
	TestsCompletedTotal, _ = meter.Int64Counter("tests_completed_total")
	TestsFailedTotal, _ = meter.Int64Counter("tests_failed_total")
	AssertionsPassedTotal, _ = meter.Int64Counter("assertions_passed_total")
	AssertionsFailedTotal, _ = meter.Int64Counter("assertions_failed_total")
	
	QueuedResults, _ = meter.Int64ObservableGauge("queued_results")
	ActiveTestRuns, _ = meter.Int64ObservableGauge("active_test_runs")
	ActiveMocks, _ = meter.Int64ObservableGauge("active_mocks")

	_, _ = meter.RegisterCallback(func(_ context.Context, o metric.Observer) error {
		o.ObserveInt64(QueuedResults, atomic.LoadInt64(&queuedResultsVal))
		o.ObserveInt64(ActiveTestRuns, atomic.LoadInt64(&activeTestRunsVal))
		o.ObserveInt64(ActiveMocks, atomic.LoadInt64(&activeMocksVal))
		return nil
	}, QueuedResults, ActiveTestRuns, ActiveMocks)

	return nil
}

// Inc is a helper to safely increment a counter if initialized.
func Inc(counter metric.Int64Counter) {
	if counter != nil {
		counter.Add(context.Background(), 1)
	}
}
