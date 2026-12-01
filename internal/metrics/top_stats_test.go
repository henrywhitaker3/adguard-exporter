package metrics

import (
	"testing"

	"github.com/henrywhitaker3/adguard-exporter/internal/adguard"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTopStatsScrapeUsesOneSnapshotDuringReplacement(t *testing.T) {
	for _, collector := range []*topMetricCollector{TopClients, TopQueriedDomains, TopBlockedDomains, TopUpstreams, TopUpstreamsAvgTimes} {
		collector.Reset()
		t.Cleanup(collector.Reset)
	}
	stats := func(value int) *adguard.Stats {
		return &adguard.Stats{
			TopClients:            []map[string]int{{"client": value}},
			TopQueriedDomains:     []map[string]int{{"queried": value}},
			TopBlockedDomains:     []map[string]int{{"blocked": value}},
			TopUpstreamsResponses: []map[string]int{{"upstream": value}},
			TopUpstreamsAvgTimes:  []map[string]float32{{"upstream": float32(value)}},
		}
	}
	RecordTopStats("server", stats(1), nil)

	ch := make(chan prometheus.Metric)
	go func() {
		topStats.Collect(ch)
		close(ch)
	}()
	first := <-ch
	RecordTopStats("server", stats(2), nil)
	collected := []prometheus.Metric{first}
	for metric := range ch {
		collected = append(collected, metric)
	}
	require.Len(t, collected, topMetricCount)
	for _, metric := range collected {
		value := &dto.Metric{}
		require.NoError(t, metric.Write(value))
		assert.Equal(t, float64(1), value.GetGauge().GetValue())
	}

	registry := prometheus.NewPedanticRegistry()
	require.NoError(t, registry.Register(topStats))
	families, err := registry.Gather()
	require.NoError(t, err)
	require.Len(t, families, topMetricCount)
	for _, family := range families {
		require.Len(t, family.Metric, 1)
		assert.Equal(t, float64(2), family.Metric[0].GetGauge().GetValue())
	}
}
