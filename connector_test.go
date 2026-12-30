package pgxgcp_test

import (
	"context"
	"os"
	"path/filepath"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/jackc/pgx/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pgx-contrib/pgxgcp"
)

var _ = Describe("Connector", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
	})

	// -------------------------------------------------------------------------
	Describe("BeforeConnect", func() {
		It("sets DialFunc on the conn config", func() {
			connector := &pgxgcp.Connector{}

			conn := &pgx.ConnConfig{}
			conn.Host = "project:region:instance"

			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			Expect(conn.DialFunc).NotTo(BeNil())
		})

		It("returns an error when invoking DialFunc with a nil dialer", func() {
			connector := &pgxgcp.Connector{}

			conn := &pgx.ConnConfig{}
			conn.Host = "project:region:instance"

			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			_, err := conn.DialFunc(ctx, "tcp", "project:region:instance:5432")
			Expect(err).To(MatchError(ContainSubstring("dialer is nil")))
		})

		It("returns an error when receiver is nil", func() {
			var connector *pgxgcp.Connector
			Expect(connector.BeforeConnect(ctx, &pgx.ConnConfig{})).To(MatchError(ContainSubstring("connector is nil")))
		})

		It("returns an error when conn config is nil", func() {
			connector := &pgxgcp.Connector{}
			Expect(connector.BeforeConnect(ctx, nil)).To(MatchError(ContainSubstring("conn config is nil")))
		})
	})

	// -------------------------------------------------------------------------
	Describe("the instance", func() {
		DescribeTable("is the one the host names",
			func(uri string) {
				conn, err := pgx.ParseConfig(uri)
				Expect(err).NotTo(HaveOccurred())

				connector := &pgxgcp.Connector{}
				Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
				// pgx reaches the dialer: it neither resolves the host nor opens a socket
				_, err = pgx.ConnectConfig(ctx, conn)
				Expect(err).To(MatchError(ContainSubstring("dialer is nil")))
			},
			Entry("in the socket directory", "postgres://user@/db?host=/cloudsql/project:region:instance"),
			Entry("in the socket directory, with a slash", "postgres://user@/db?host=/cloudsql/project:region:instance/"),
			Entry("in a project with a domain", "postgres://user@/db?host=/cloudsql/example.com:project:region:instance"),
			Entry("as the host itself", "postgres://user@/db?host=project:region:instance&sslmode=disable"),
		)

		DescribeTable("is none when the host names none",
			func(host string) {
				connector, err := pgxgcp.NewConnector(ctx)
				Expect(err).NotTo(HaveOccurred())

				conn := &pgx.ConnConfig{}
				conn.Host = host

				Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
				Expect(conn.DialFunc).To(BeNil())
				Expect(conn.LookupFunc).To(BeNil())
				Expect(connector.Dialer).To(BeNil())
				Expect(connector.Close()).To(Succeed())
			},
			Entry("a name", "localhost"),
			Entry("a domain", "db.example.com"),
			Entry("an IPv4 address", "127.0.0.1"),
			Entry("an IPv6 address", "::1"),
			Entry("a full IPv6 address", "2001:db8:0:0:0:0:0:1"),
			Entry("a socket directory", "/var/run/postgresql"),
			Entry("nothing", ""),
		)

		It("is the one of the option, whatever the host is", func() {
			GinkgoT().Setenv("GOOGLE_APPLICATION_CREDENTIALS", credentials())

			connector, err := pgxgcp.NewConnector(ctx, pgxgcp.WithInstanceConnectionName("project:region:instance"))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(connector.Close)
			Expect(connector.Dialer).NotTo(BeNil())

			conn := &pgx.ConnConfig{}
			conn.Host = "localhost"
			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			Expect(conn.DialFunc).NotTo(BeNil())
		})
	})

	// -------------------------------------------------------------------------
	Describe("the credentials", func() {
		var conn *pgx.ConnConfig

		BeforeEach(func() {
			conn = &pgx.ConnConfig{}
			conn.Host = "/cloudsql/project:region:instance"
		})

		It("are read at the first connection to an instance", func() {
			GinkgoT().Setenv("GOOGLE_APPLICATION_CREDENTIALS", credentials())

			connector, err := pgxgcp.NewConnector(ctx)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(connector.Close)
			Expect(connector.Dialer).To(BeNil())

			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			dialer := connector.Dialer
			Expect(dialer).NotTo(BeNil())

			// the next connection has the same dialer
			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			Expect(connector.Dialer).To(BeIdenticalTo(dialer))
		})

		It("return an error when there are none", func() {
			GinkgoT().Setenv("GOOGLE_APPLICATION_CREDENTIALS", filepath.Join(GinkgoT().TempDir(), "missing.json"))

			connector, err := pgxgcp.NewConnector(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(connector.BeforeConnect(ctx, conn)).NotTo(Succeed())
		})

		It("are not read once the connector is closed", func() {
			connector, err := pgxgcp.NewConnector(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(connector.Close()).To(Succeed())
			Expect(connector.BeforeConnect(ctx, conn)).To(MatchError(ContainSubstring("connector is closed")))
		})
	})

	// -------------------------------------------------------------------------
	Describe("Close", func() {
		It("returns nil on a nil receiver", func() {
			var connector *pgxgcp.Connector
			Expect(connector.Close()).To(Succeed())
		})

		It("returns nil when Dialer is nil", func() {
			connector := &pgxgcp.Connector{}
			Expect(connector.Close()).To(Succeed())
		})
	})

	// -------------------------------------------------------------------------
	Describe("Options and NewConnector", func() {
		It("returns an error when NewConnector receives invalid credentials JSON", func() {
			_, err := pgxgcp.NewConnector(
				ctx,
				nil,
				pgxgcp.WithDialerOptions(nil, cloudsqlconn.WithCredentialsJSON([]byte("not-json"))),
				pgxgcp.WithDialOptions(nil, cloudsqlconn.WithPublicIP()),
				pgxgcp.WithInstanceConnectionName("project:region:instance"),
			)
			Expect(err).To(HaveOccurred())
		})
	})

	// -------------------------------------------------------------------------
	Describe("Integration", Ordered, func() {
		var connector *pgxgcp.Connector

		BeforeAll(func() {
			if os.Getenv("PGXGCP_CLOUD_SQL_INSTANCE") == "" {
				Skip("PGXGCP_CLOUD_SQL_INSTANCE not set")
			}

			var err error
			connector, err = pgxgcp.NewConnector(ctx, pgxgcp.WithInstanceConnectionName(os.Getenv("PGXGCP_CLOUD_SQL_INSTANCE")))
			Expect(err).NotTo(HaveOccurred())
		})

		AfterAll(func() {
			if connector != nil {
				Expect(connector.Close()).To(Succeed())
			}
		})

		It("Connect returns a Connector with a non-nil Dialer", func() {
			Expect(connector.Dialer).NotTo(BeNil())
		})

		It("BeforeConnect sets DialFunc for the Cloud SQL instance", func() {
			conn := &pgx.ConnConfig{}
			conn.Host = os.Getenv("PGXGCP_CLOUD_SQL_INSTANCE")

			Expect(connector.BeforeConnect(ctx, conn)).To(Succeed())
			Expect(conn.DialFunc).NotTo(BeNil())
		})

		It("Close succeeds without error", func() {
			Expect(connector.Close()).To(Succeed())
			connector = nil
		})
	})
})

// credentials returns the path of a made-up credentials file.
func credentials() string {
	path := filepath.Join(GinkgoT().TempDir(), "credentials.json")
	Expect(os.WriteFile(path, []byte(`{"type":"authorized_user","client_id":"fake-id","client_secret":"fake-secret","refresh_token":"fake-token"}`), 0o600)).To(Succeed())
	return path
}
