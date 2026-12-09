package db_test

import (
	"context"
	"database/sql"
	"math"

	"github.com/navidrome/navidrome/db"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pressly/goose/v3"
)

var _ = Describe("Official Navidrome databases", func() {
	var database *sql.DB
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
		goose.SetBaseFS(db.EmbedMigrations)
		var err error
		database, err = sql.Open(db.Dialect, "file::memory:")
		Expect(err).ToNot(HaveOccurred())
		database.SetMaxOpenConns(1)
		DeferCleanup(database.Close)
		_, err = database.ExecContext(ctx, `CREATE TABLE goose_db_version (id INTEGER PRIMARY KEY AUTOINCREMENT,
			version_id INTEGER NOT NULL, is_applied INTEGER NOT NULL, tstamp TIMESTAMP DEFAULT (datetime('now')))`)
		Expect(err).ToNot(HaveOccurred())
	})

	apply := func(versions ...int64) {
		for _, v := range versions {
			_, err := database.ExecContext(ctx, "INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, 1)", v)
			Expect(err).ToNot(HaveOccurred())
		}
	}
	recorded := func() []int64 {
		rows, err := database.QueryContext(ctx, "SELECT version_id FROM goose_db_version ORDER BY id")
		Expect(err).ToNot(HaveOccurred())
		defer rows.Close()
		var versions []int64
		for rows.Next() {
			var v int64
			Expect(rows.Scan(&v)).To(Succeed())
			versions = append(versions, v)
		}
		Expect(rows.Err()).To(Succeed())
		return versions
	}

	It("records the migrations official Navidrome already applied under the fork's numbers", func() {
		apply(20200130083147, 20260714120000, 20260712211040)

		official, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).ToNot(HaveOccurred())
		Expect(official).To(BeTrue())
		Expect(recorded()).To(Equal([]int64{20200130083147, 20260714120000, 20260712211040,
			20270101010119, 20270101010120}))
	})

	It("changes nothing the second time", func() {
		apply(20260712211040)
		_, err := db.AdoptOfficialMigrations(ctx, database)
		Expect(err).ToNot(HaveOccurred())
		before := recorded()

		official, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).ToNot(HaveOccurred())
		Expect(official).To(BeTrue())
		Expect(recorded()).To(Equal(before))
	})

	It("leaves a database that only ever ran this fork alone", func() {
		apply(20200130083147, 20270101010101, 20270101010119)

		official, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).ToNot(HaveOccurred())
		Expect(official).To(BeFalse())
		Expect(recorded()).To(HaveLen(3))
	})

	It("refuses a database from a newer official Navidrome without changing it", func() {
		apply(20260712211040, 20261201000000)

		_, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).To(MatchError(ContainSubstring("newer official Navidrome")))
		Expect(recorded()).To(Equal([]int64{20260712211040, 20261201000000}))
	})

	It("refuses an official migration dated after the fork's own numbers", func() {
		apply(20270315120000)

		_, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).To(MatchError(ContainSubstring("newer official Navidrome")))
	})

	It("does not refuse a database the fork has already used", func() {
		apply(20261201000000, 20270101010119)

		_, err := db.AdoptOfficialMigrations(ctx, database)

		Expect(err).ToNot(HaveOccurred())
	})

	It("maps only to migrations that exist under the fork's number", func() {
		migrations, err := goose.CollectMigrations("migrations", 0, math.MaxInt64)
		Expect(err).ToNot(HaveOccurred())
		versions := map[int64]bool{}
		for _, m := range migrations {
			versions[m.Version] = true
		}
		for official, fork := range db.OfficialMigrations {
			Expect(versions).To(HaveKey(fork))
			Expect(versions).ToNot(HaveKey(official))
		}
	})
})
