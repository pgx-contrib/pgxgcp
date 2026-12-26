package pgxgcp

import "cloud.google.com/go/cloudsqlconn"

// ConnectorOption configures a [Connector].
type ConnectorOption func(*connectorConfig)

type connectorConfig struct {
	dialerOptions          []cloudsqlconn.Option
	dialOptions            []cloudsqlconn.DialOption
	instanceConnectionName string
}

func newConnectorConfig(opts ...ConnectorOption) *connectorConfig {
	cfg := &connectorConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}
	return cfg
}

// WithDialerOptions appends [cloudsqlconn.Option] values passed to
// [cloudsqlconn.NewDialer].
func WithDialerOptions(opts ...cloudsqlconn.Option) ConnectorOption {
	return func(c *connectorConfig) {
		for _, opt := range opts {
			if opt != nil {
				c.dialerOptions = append(c.dialerOptions, opt)
			}
		}
	}
}

// WithDialOptions appends [cloudsqlconn.DialOption] values passed to each
// [cloudsqlconn.Dialer.Dial] call.
func WithDialOptions(opts ...cloudsqlconn.DialOption) ConnectorOption {
	return func(c *connectorConfig) {
		for _, opt := range opts {
			if opt != nil {
				c.dialOptions = append(c.dialOptions, opt)
			}
		}
	}
}

// WithInstanceConnectionName overrides the Cloud SQL instance connection name
// (project:region:instance) used when dialing. When empty, [pgx.ConnConfig.Host]
// is used.
func WithInstanceConnectionName(name string) ConnectorOption {
	return func(c *connectorConfig) {
		c.instanceConnectionName = name
	}
}

// CacherOption configures a GCP [pgxcache.QueryCacher] implementation.
type CacherOption func(*cacherConfig)

type cacherConfig struct {
	closeClient bool
}

func newCacherConfig(opts ...CacherOption) *cacherConfig {
	cfg := &cacherConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}
	return cfg
}

// WithCloseClient controls whether Close closes the underlying GCP SDK client.
// Defaults to false so caller-owned clients are not closed unexpectedly.
func WithCloseClient(close bool) CacherOption {
	return func(c *cacherConfig) {
		c.closeClient = close
	}
}
