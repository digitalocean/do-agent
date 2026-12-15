package main

import (
	"errors"
	"fmt"
	"hash/fnv"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/alecthomas/kingpin/v2"
	"github.com/digitalocean/do-agent/internal/flags"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/model"

	"github.com/digitalocean/do-agent/internal/log"
	"github.com/digitalocean/do-agent/internal/process"
	"github.com/digitalocean/do-agent/pkg/clients/roundtrippers"
	"github.com/digitalocean/do-agent/pkg/clients/tsclient"
	"github.com/digitalocean/do-agent/pkg/collector"
	"github.com/digitalocean/do-agent/pkg/decorate"
	"github.com/digitalocean/do-agent/pkg/decorate/compat"
	"github.com/digitalocean/do-agent/pkg/writer"
)

var (
	config struct {
		targets                    map[string]string
		metadataURL                *url.URL
		authURL                    *url.URL
		bearerToken                string
		bearerTokenFile            string
		allowUnsafeBearerTokenFile bool
		sonarEndpoint              string
		stdoutOnly                 bool
		debug                      bool
		syslog                     bool
		noProcesses                bool
		noNode                     bool
		kubernetes                 string
		dbaas                      string
		mongodb                    string
		webListenAddress           string
		webListen                  bool
		additionalLabels           []string
		defaultMaxBatchSize        int
		defaultMaxMetricLength     int
		promAddr                   string
		diMetricsPath              string
		gpuMetricsPath             string
		topK                       int
		scrapeTimeout              time.Duration
	}

	// additionalParams is a list of extra command line flags to append
	// this is mostly needed for appending node_exporter flags when necessary.
	additionalParams []string

	// disabledCollectors is a hash used by disableCollectors to prevent
	// duplicate entries
	disabledCollectors = map[string]interface{}{}
)

const internalProxyURL = "http://169.254.169.254"

const (
	defaultAuthURL          = internalProxyURL
	defaultSonarURL         = ""
	defaultWebListenAddress = "127.0.0.1:9100"

	processScrapingDropletPct = 50
)

var defaultMetadataURL = fmt.Sprintf("%s/metadata", internalProxyURL)

func init() {
	kingpin.CommandLine.Name = "do-agent"

	kingpin.Flag("auth-host", "Endpoint to use for obtaining droplet app key").
		Default(defaultAuthURL).
		Envar("DO_AGENT_AUTH_URL").
		URLVar(&config.authURL)

	kingpin.Flag("metadata-host", "Endpoint to use for obtaining droplet metadata").
		Default(defaultMetadataURL).
		URLVar(&config.metadataURL)

	kingpin.Flag("sonar-host", "Endpoint to use for delivering metrics").
		Default(defaultSonarURL).
		Envar("DO_AGENT_SONAR_HOST").
		StringVar(&config.sonarEndpoint)

	kingpin.Flag("stdout-only", "write all metrics to stdout only").
		BoolVar(&config.stdoutOnly)

	kingpin.Flag("debug", "display debug information to stdout").
		BoolVar(&config.debug)

	kingpin.Flag("syslog", "enable logging to syslog").
		BoolVar(&config.syslog)

	kingpin.Flag("k8s-metrics-path", "enable DO Kubernetes metrics collection (this must be a DOKS metrics endpoint)").
		StringVar(&config.kubernetes)

	kingpin.Flag("bearer-token", "sets the `Authorization` header on requests to the DOKS metrics endpoint (`--k8s-metrics-path`) with the configured bearer token (mutually exclusive with `bearer-token-file`)").
		StringVar(&config.bearerToken)

	kingpin.Flag("bearer-token-file", fmt.Sprintf("sets the `Authorization` header on requests to the DOKS metrics endpoint (`--k8s-metrics-path`) with the bearer token read from the configured file; must be %s or %s (mutually exclusive with `bearer-token`)", roundtrippers.AllowedBearerTokenFilePath, roundtrippers.AllowedBearerTokenFilePathRun)).
		StringVar(&config.bearerTokenFile)

	kingpin.Flag("allow-unsafe-bearer-token-file", "DEPRECATED compatibility flag: allow --bearer-token-file to read any path instead of only the Kubernetes service account token paths (will be removed in a future major release)").
		BoolVar(&config.allowUnsafeBearerTokenFile)

	kingpin.Flag("no-collector.processes", "disable processes cpu/memory collection").
		Default("true").
		BoolVar(&config.noProcesses)

	kingpin.Flag("no-collector.node", "disable processes node collection").
		Default("false").
		BoolVar(&config.noNode)

	kingpin.Flag("dbaas-metrics-path", "enable DO DBAAS metrics collection (this must be a DO DBAAS metrics endpoint)").
		StringVar(&config.dbaas)

	kingpin.Flag("mongodb-metrics-path", "enable DO DBAAS MongoDB metrics collection (this must be a DO DBAAS metrics endpoint)").
		StringVar(&config.mongodb)

	kingpin.Flag("metrics-path", "enable metrics collection from a prometheus endpoint").
		StringVar(&config.promAddr)

	kingpin.Flag("gpu-metrics-path", "enable GPU metrics collection from a prometheus endpoint (e.g., AMD device-metrics-exporter)").
		StringVar(&config.gpuMetricsPath)

	kingpin.Flag("di-metrics-path", "enable Dedicated Inference (DI) metrics collection from a prometheus endpoint").
		StringVar(&config.diMetricsPath)

	kingpin.Flag("web.listen", "enable a local endpoint for scrapeable prometheus metrics as well").
		Default("false").
		BoolVar(&config.webListen)

	kingpin.Flag("web.listen-address", `write prometheus metrics to the specified port (ex. ":9100")`).
		Default(defaultWebListenAddress).
		StringVar(&config.webListenAddress)

	kingpin.Flag("additional-label", "key value pairs for labels to add to all metrics (ex: user_id:1234)").StringsVar(&config.additionalLabels)

	kingpin.Flag("max-batch-size", "default max batch size for sending metrics. This will be overridden after first write").
		IntVar(&config.defaultMaxBatchSize)
	kingpin.Flag("max-metric-length", "default max metric length for metrics. This will be overridden after first write").
		IntVar(&config.defaultMaxMetricLength)

	kingpin.Flag("process-topk", "number of top processes to scrape").Default("30").IntVar(&config.topK)

	kingpin.Flag("scrape-timeout", "timeout for scraping metrics").
		Default("30s").
		DurationVar(&config.scrapeTimeout)

}

func initConfig() {
	os.Args = append(os.Args, additionalParams...)

	// read flags from cli directly first so we have access to them
	flags.Init(os.Args[1:])

	// parse all command line flags which are defined across the app
	kingpin.HelpFlag.Short('h')
	kingpin.Parse()

}

func checkConfig() error {
	var err error
	for name, uri := range config.targets {
		if _, err = url.Parse(uri); err != nil {
			return fmt.Errorf("url for target %q is not valid: %w", name, err)
		}
	}

	if config.bearerTokenFile != "" && config.bearerToken != "" {
		return errors.New("both mutually exclusive flags --bearer-token and --bearer-token-file set")
	}

	if config.allowUnsafeBearerTokenFile {
		if config.bearerTokenFile != "" {
			log.Error("DEPRECATION WARNING: --allow-unsafe-bearer-token-file is set; --bearer-token-file may read arbitrary files. This compatibility mode will be removed in a future major release.")
		}
	} else if err := roundtrippers.ValidateBearerTokenFile(config.bearerTokenFile); err != nil {
		return err
	}

	return nil
}

func toggleGradualRollouts() {
	hostname, err := os.Hostname()
	if err != nil {
		return
	}

	hash := fnv.New64a()
	_, err = hash.Write([]byte(hostname))
	if err != nil {
		return
	}

	if hash.Sum64()%100 <= processScrapingDropletPct {
		log.Debug("Enabling process scraping")
		config.noProcesses = false
	}
}

func initWriter(wc *prometheus.CounterVec) (metricWriter, limiter) {
	if config.stdoutOnly {
		return writer.NewFile(os.Stdout, wc), &constThrottler{wait: 10 * time.Second}
	}

	tsc := newTimeseriesClient()
	return writer.NewSonar(tsc, wc), tsc
}

func initDecorator() decorate.Chain {
	chain := decorate.Chain{
		compat.Names{},
		compat.Disk{},
		compat.CPU{},
		decorate.LowercaseNames{},
	}

	if !config.noProcesses {
		chain = append(chain, decorate.TopK{K: uint(config.topK), N: "sonar_process_"}) // TopK sonar processes
	}

	// If additionalLabels provided convert into decorator
	if len(config.additionalLabels) != 0 {
		chain = append(chain, decorate.LabelAppender(convertToLabelPairs(config.additionalLabels)))
	}

	return chain
}

// initAggregatorSpecs initializes the field aggregation specifications.
// The map's key is the prometheus metric name to aggregate over, and the value is the label to aggregate away.
// The metric name should be in the format expected after the decorators are applied, e.g., lowercase.
func initAggregatorSpecs() map[string][]string {
	aggregateSpecs := make(map[string][]string)

	for k, v := range dropletAggregationSpec {
		aggregateSpecs[k] = append(aggregateSpecs[k], v...)
	}

	if config.dbaas != "" {
		for k, v := range dbaasAggregationSpec {
			aggregateSpecs[k] = append(aggregateSpecs[k], v...)
		}
	}

	if config.mongodb != "" {
		for k, v := range mongoAggregationSpec {
			aggregateSpecs[k] = append(aggregateSpecs[k], v...)
		}

	}

	if config.kubernetes != "" {
		for k, v := range k8sAggregationSpec {
			aggregateSpecs[k] = append(aggregateSpecs[k], v...)
		}
	}

	if config.gpuMetricsPath != "" {
		for k, v := range gpuAggregationSpec {
			aggregateSpecs[k] = append(aggregateSpecs[k], v...)
		}
	}
	if config.diMetricsPath != "" {
		for k, v := range diAggregationSpec {
			aggregateSpecs[k] = append(aggregateSpecs[k], v...)
		}
	}
	return aggregateSpecs
}

// WrappedTSClient wraps the tsClient and adds a Name method to it
type WrappedTSClient struct {
	tsclient.Client
}

// Name returns the name of the client
func (m *WrappedTSClient) Name() string { return "tsclient" }

func newTimeseriesClient() *WrappedTSClient {
	clientOptions := []tsclient.ClientOptFn{
		tsclient.WithUserAgent(fmt.Sprintf("do-agent-%s", version)),
		tsclient.WithRadarEndpoint(config.authURL.String()),
		tsclient.WithMetadataEndpoint(config.metadataURL.String()),
		tsclient.WithDefaultLimits(config.defaultMaxBatchSize, config.defaultMaxMetricLength),
	}

	if config.sonarEndpoint != "" {
		clientOptions = append(clientOptions, tsclient.WithWharfEndpoint(config.sonarEndpoint))
	}

	tsClient := tsclient.New(clientOptions...)
	wrappedTSClient := &WrappedTSClient{tsClient}

	return wrappedTSClient
}

// initCollectors initializes the prometheus collectors. By default this
// includes node_exporter and buildInfo for each remote target
func initCollectors() []prometheus.Collector {
	// buildInfo provides build information for tracking metrics internally
	cols := []prometheus.Collector{
		buildInfo,
		diagnosticMetric,
	}

	if config.kubernetes != "" {
		cols = appendKubernetesCollectors(cols)
	}

	// Top process collection
	if !config.noProcesses {
		cols = append(cols, process.NewProcessCollector())
	}

	if config.dbaas != "" {
		k, err := collector.NewScraper("dodbaas", config.dbaas, nil, dbaasWhitelist, collector.WithTimeout(config.scrapeTimeout))
		if err != nil {
			log.Error("Failed to initialize DO DBaaS metrics collector: %+v", err)
		} else {
			cols = append(cols, k)
		}
	}

	if config.mongodb != "" {
		k, err := collector.NewScraper("mongodb", config.mongodb, nil, dbaasWhitelist, collector.WithTimeout(config.scrapeTimeout))
		if err != nil {
			log.Error("Failed to initialize DO DBaaS MongoDB metrics collector: %+v", err)
		} else {
			cols = append(cols, k)
		}
	}

	if config.promAddr != "" {
		k, err := collector.NewScraper("prometheus", config.promAddr, nil, nil, collector.WithTimeout(config.scrapeTimeout))
		if err != nil {
			log.Error("Failed to initialize generic metrics collector: %+v", err)
		} else {
			cols = append(cols, k)
		}
	}

	if config.diMetricsPath != "" {
		di, err := collector.NewScraper("di", config.diMetricsPath, nil, diWhitelist, collector.WithTimeout(config.scrapeTimeout))
		if err != nil {
			log.Error("Failed to initialize DI metrics collector: %+v", err)
		} else {
			cols = append(cols, di)
		}
	}

	if config.gpuMetricsPath != "" {
		gpu, err := collector.NewScraper("gpu", config.gpuMetricsPath, nil, gpuWhitelist, collector.WithTimeout(config.scrapeTimeout))
		if err != nil {
			log.Error("Failed to initialize GPU metrics collector: %+v", err)
		} else {
			cols = append(cols, gpu)
		}
	}

	// create the default DO agent to collect metrics about
	// this device
	if !config.noNode {
		node, err := collector.NewNodeCollector()
		if err != nil {
			log.Fatal("failed to create DO agent: %+v", err)
		}
		log.Debug("%d node_exporter collectors were registered", len(node.Collectors()))

		for name := range node.Collectors() {
			log.Debug("node_exporter collector registered %q", name)
		}
		cols = append(cols, node)
	}

	return cols
}

// appendKubernetesCollectors appends a kubernetes metrics collector if it can be initialized successfully
func appendKubernetesCollectors(cols []prometheus.Collector) []prometheus.Collector {
	opts := []collector.Option{
		collector.WithTimeout(config.scrapeTimeout),
		collector.WithLogLevel(log.LevelDebug),
	}

	if config.bearerToken != "" {
		opts = append(opts, collector.WithBearerToken(config.bearerToken))
	}

	if config.bearerTokenFile != "" {
		if config.allowUnsafeBearerTokenFile {
			opts = append(opts, collector.WithUnsafeBearerTokenFile(config.bearerTokenFile))
		} else {
			opts = append(opts, collector.WithBearerTokenFile(config.bearerTokenFile))
		}
	}

	k, err := collector.NewScraper("dokubernetes", config.kubernetes, nil, k8sWhitelist, opts...)
	if err != nil {
		log.Error("Failed to initialize DO Kubernetes metrics: %+v", err)
		return cols
	}
	cols = append(cols, k)
	return cols
}

// disableCollectors disables collectors by names by adding a list of
// --no-collector.<name> flags to additionalParams
func disableCollectors(names ...string) {
	f := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := disabledCollectors[name]; ok {
			// already disabled
			continue
		}

		disabledCollectors[name] = nil
		f = append(f, disableCollectorFlag(name))
	}

	additionalParams = append(additionalParams, f...)
}

// disableCollectorFlag creates the correct cli flag for the given collector name
func disableCollectorFlag(name string) string {
	return fmt.Sprintf("--no-collector.%s", name)
}

func convertToLabelPairs(s []string) []*dto.LabelPair {
	l := make([]*dto.LabelPair, 0, len(s))
	for _, lbl := range s {
		vals := strings.SplitN(lbl, ":", 2)
		if len(vals) != 2 { // require a key value pair
			log.Fatal("Bad additional-label %s, must be in the format of <key>:<value>", lbl)
		}

		if !model.LabelName(vals[0]).IsValid() {
			log.Fatal("Bad additional-label name %s", vals[0])
		}

		if !model.LabelValue(vals[1]).IsValid() {
			log.Fatal("Bad additional-label value %s", vals[1])
		}

		l = append(l, &dto.LabelPair{
			Name:  &vals[0],
			Value: &vals[1],
		})
	}

	return l
}
