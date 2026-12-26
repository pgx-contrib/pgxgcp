package pgxgcp_test

import (
	"context"
	"os"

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
			connector, err = pgxgcp.NewConnector(ctx)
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
