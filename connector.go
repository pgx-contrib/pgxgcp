// Package pgxgcp provides Google Cloud integrations for pgx v5, including a
// Cloud SQL connector and pgxcache backends for Firestore, Datastore, and
// Cloud Storage.
package pgxgcp

import (
	"context"
	"errors"
	"io"
	"net"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/jackc/pgx/v5"
)

var _ io.Closer = (*Connector)(nil)

// Connector connects to a Cloud SQL instance using the Cloud SQL Go Connector.
type Connector struct {
	// Dialer is the underlying dialer used to connect to the Cloud SQL instance.
	Dialer *cloudsqlconn.Dialer
	config *connectorConfig
}

// NewConnector creates a new [Connector] configured with opts.
func NewConnector(ctx context.Context, opts ...ConnectorOption) (*Connector, error) {
	cfg := newConnectorConfig(opts...)

	dialer, err := cloudsqlconn.NewDialer(ctx, cfg.dialerOptions...)
	if err != nil {
		return nil, err
	}

	return &Connector{
		Dialer: dialer,
		config: cfg,
	}, nil
}

func (x *Connector) cfg() *connectorConfig {
	if x.config != nil {
		return x.config
	}
	return &connectorConfig{}
}

// Close closes the connector and releases all resources held by the underlying dialer.
func (x *Connector) Close() error {
	if x == nil || x.Dialer == nil {
		return nil
	}

	return x.Dialer.Close()
}

// BeforeConnect is called before a new connection is made. It is passed a copy of the underlying pgx.ConnConfig and
// will not impact any existing open connections.
func (x *Connector) BeforeConnect(ctx context.Context, conn *pgx.ConnConfig) error {
	if x == nil {
		return errors.New("pgxgcp: connector is nil")
	}
	if conn == nil {
		return errors.New("pgxgcp: conn config is nil")
	}

	cfg := x.cfg()
	instance := cfg.instanceConnectionName
	if instance == "" {
		instance = conn.Host
	}
	dialOpts := cfg.dialOptions

	conn.DialFunc = func(ctx context.Context, _ string, _ string) (net.Conn, error) {
		if x.Dialer == nil {
			return nil, errors.New("pgxgcp: dialer is nil")
		}
		return x.Dialer.Dial(ctx, instance, dialOpts...)
	}

	return nil
}
