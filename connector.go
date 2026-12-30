// Package pgxgcp provides Google Cloud SQL connectivity for pgx v5 via the
// Cloud SQL Go Connector.
package pgxgcp

import (
	"context"
	"errors"
	"io"
	"net"
	"regexp"
	"strings"
	"sync"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/jackc/pgx/v5"
)

var _ io.Closer = (*Connector)(nil)

// socketDir is the directory of the Unix sockets of Cloud SQL, as on Cloud Run.
// Its sockets are not used: a host in it only names an instance.
const socketDir = "/cloudsql/"

// connectionName matches an instance connection name, project:region:instance.
// The project may have a domain, as in example.com:project.
var connectionName = regexp.MustCompile(`^[^:/]+(:[^:/]+)?:[^:/]+:[^:/]+$`)

// Connector connects to a Cloud SQL instance using the Cloud SQL Go Connector.
type Connector struct {
	// Dialer is the underlying dialer used to connect to the Cloud SQL instance.
	// Without [WithInstanceConnectionName] it is nil until the first connection
	// to an instance.
	Dialer *cloudsqlconn.Dialer
	config *connectorConfig
	mu     sync.Mutex
	closed bool
}

// NewConnector creates a new [Connector] configured with opts.
//
// With [WithInstanceConnectionName] it creates the dialer, and fails without
// Google credentials. Otherwise the first connection to an instance does, so a
// connector that never meets one needs no credentials.
func NewConnector(ctx context.Context, opts ...Option) (*Connector, error) {
	connector := &Connector{config: newConnectorConfig(opts...)}

	if connector.config.instanceConnectionName != "" {
		if _, err := connector.dialer(ctx); err != nil {
			return nil, err
		}
	}

	return connector, nil
}

// dialer returns the dialer, and creates it when there is none yet.
func (x *Connector) dialer(ctx context.Context) (*cloudsqlconn.Dialer, error) {
	x.mu.Lock()
	defer x.mu.Unlock()

	// A connector that NewConnector did not make has only the dialer it is given.
	if x.Dialer != nil || x.config == nil {
		return x.Dialer, nil
	}

	if x.closed {
		return nil, errors.New("pgxgcp: connector is closed")
	}

	// The dialer outlives the connection it is created for.
	dialer, err := cloudsqlconn.NewDialer(context.WithoutCancel(ctx), x.config.dialerOptions...)
	if err != nil {
		return nil, err
	}

	x.Dialer = dialer
	return dialer, nil
}

func (x *Connector) cfg() *connectorConfig {
	if x.config != nil {
		return x.config
	}
	return &connectorConfig{}
}

// Close closes the connector and releases all resources held by the underlying dialer.
func (x *Connector) Close() error {
	if x == nil {
		return nil
	}

	x.mu.Lock()
	defer x.mu.Unlock()

	x.closed = true
	if x.Dialer == nil {
		return nil
	}

	return x.Dialer.Close()
}

// BeforeConnect is called before a new connection is made. It is passed a copy of the underlying pgx.ConnConfig and
// will not impact any existing open connections.
//
// It connects to the instance of [WithInstanceConnectionName], or else to the
// one the host names: /cloudsql/project:region:instance, as on Cloud Run, or
// project:region:instance. With any other host it does nothing.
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
		instance = instanceOf(conn.Host)
	}
	if instance == "" {
		return nil
	}

	dialer, err := x.dialer(ctx)
	if err != nil {
		return err
	}

	dialOpts := cfg.dialOptions
	conn.DialFunc = func(ctx context.Context, _ string, _ string) (net.Conn, error) {
		if dialer == nil {
			return nil, errors.New("pgxgcp: dialer is nil")
		}
		return dialer.Dial(ctx, instance, dialOpts...)
	}
	// The dialer finds the address of the instance: the host is not one to
	// resolve.
	conn.LookupFunc = func(_ context.Context, host string) ([]string, error) {
		return []string{host}, nil
	}

	return nil
}

// instanceOf returns the instance connection name in host, or nothing when host
// has none.
func instanceOf(host string) string {
	name := strings.TrimSuffix(strings.TrimPrefix(host, socketDir), "/")
	if !connectionName.MatchString(name) {
		return ""
	}
	return name
}
