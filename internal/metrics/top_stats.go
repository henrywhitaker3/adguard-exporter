package metrics

import (
	"maps"
	"sync"

	"github.com/henrywhitaker3/adguard-exporter/internal/adguard"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	topClients = iota
	topQueriedDomains
	topBlockedDomains
	topUpstreams
	topUpstreamsAvgTimes
	topMetricCount
)

var topDescriptions = [topMetricCount]*prometheus.Desc{
	prometheus.NewDesc(
		"adguard_top_clients",
		"The number of queries for the top clients",
		[]string{"server", "client", "name"},
		nil,
	),
	prometheus.NewDesc(
		"adguard_top_queried_domains",
		"The number of queries for the top domains",
		[]string{"server", "domain"},
		nil,
	),
	prometheus.NewDesc(
		"adguard_top_blocked_domains",
		"The number of blocked queries for the top domains",
		[]string{"server", "domain"},
		nil,
	),
	prometheus.NewDesc(
		"adguard_top_upstreams",
		"The number of repsonses for the top upstream servers",
		[]string{"server", "upstream"},
		nil,
	),
	prometheus.NewDesc(
		"adguard_top_upstreams_avg_response_time_seconds",
		"The average response time for each of the top upstream servers",
		[]string{"server", "upstream"},
		nil,
	),
}

type topSnapshot [topMetricCount][]prometheus.Metric

type topStatsCollector struct {
	mu      sync.RWMutex
	servers map[string]topSnapshot
}

type topMetricCollector struct {
	index int
}

var (
	topStats             = &topStatsCollector{servers: map[string]topSnapshot{}}
	TopClients           = &topMetricCollector{topClients}
	TopQueriedDomains    = &topMetricCollector{topQueriedDomains}
	TopBlockedDomains    = &topMetricCollector{topBlockedDomains}
	TopUpstreams         = &topMetricCollector{topUpstreams}
	TopUpstreamsAvgTimes = &topMetricCollector{topUpstreamsAvgTimes}
)

func RecordTopStats(server string, stats *adguard.Stats, names map[string]string) {
	values := [topMetricCount]map[string]float64{}
	for i := range values {
		values[i] = map[string]float64{}
	}
	for _, entry := range stats.TopClients {
		for key, value := range entry {
			values[topClients][key] = float64(value)
		}
	}
	for _, entry := range stats.TopQueriedDomains {
		for key, value := range entry {
			values[topQueriedDomains][key] = float64(value)
		}
	}
	for _, entry := range stats.TopBlockedDomains {
		for key, value := range entry {
			values[topBlockedDomains][key] = float64(value)
		}
	}
	for _, entry := range stats.TopUpstreamsResponses {
		for key, value := range entry {
			values[topUpstreams][key] = float64(value)
		}
	}
	for _, entry := range stats.TopUpstreamsAvgTimes {
		for key, value := range entry {
			values[topUpstreamsAvgTimes][key] = float64(value)
		}
	}

	var snapshot topSnapshot
	for i, entries := range values {
		for key, value := range entries {
			labels := []string{server, key}
			if i == topClients {
				name := names[key]
				if name == "" {
					name = key
				}
				labels = append(labels, name)
			}
			snapshot[i] = append(
				snapshot[i],
				prometheus.MustNewConstMetric(
					topDescriptions[i],
					prometheus.GaugeValue,
					value,
					labels...),
			)
		}
	}

	topStats.mu.Lock()
	servers := make(map[string]topSnapshot, len(topStats.servers)+1)
	maps.Copy(servers, topStats.servers)
	servers[server] = snapshot
	topStats.servers = servers
	topStats.mu.Unlock()
}

func (c *topStatsCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range topDescriptions {
		ch <- desc
	}
}

func (c *topStatsCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	servers := c.servers
	c.mu.RUnlock()
	for _, snapshot := range servers {
		for _, group := range snapshot {
			for _, metric := range group {
				ch <- metric
			}
		}
	}
}

func (c *topMetricCollector) Describe(ch chan<- *prometheus.Desc) { ch <- topDescriptions[c.index] }

func (c *topMetricCollector) Collect(ch chan<- prometheus.Metric) {
	topStats.mu.RLock()
	servers := topStats.servers
	topStats.mu.RUnlock()
	for _, snapshot := range servers {
		for _, metric := range snapshot[c.index] {
			ch <- metric
		}
	}
}

func (c *topMetricCollector) Reset() {
	topStats.mu.Lock()
	servers := make(map[string]topSnapshot, len(topStats.servers))
	for server, snapshot := range topStats.servers {
		snapshot[c.index] = nil
		servers[server] = snapshot
	}
	topStats.servers = servers
	topStats.mu.Unlock()
}
