package pgxgcp

import "cloud.google.com/go/cloudsqlconn"

// Option configures a [Connector].
type Option func(*connectorConfig)

type connectorConfig struct {
	dialerOptions          []cloudsqlconn.Option
	dialOptions            []cloudsqlconn.DialOption
	instanceConnectionName string
}

func newConnectorConfig(opts ...Option) *connectorConfig {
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
func WithDialerOptions(opts ...cloudsqlconn.Option) Option {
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
func WithDialOptions(opts ...cloudsqlconn.DialOption) Option {
	return func(c *connectorConfig) {
		for _, opt := range opts {
			if opt != nil {
				c.dialOptions = append(c.dialOptions, opt)
			}
		}
	}
}

// WithInstanceConnectionName overrides the Cloud SQL instance connection name
// (project:region:instance) used when dialing, whatever the host is. When empty,
// the instance is the one [pgx.ConnConfig.Host] names, if any.
func WithInstanceConnectionName(name string) Option {
	return func(c *connectorConfig) {
		c.instanceConnectionName = name
	}
}
