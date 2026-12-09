package db

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/navidrome/navidrome/log"
	"github.com/pressly/goose/v3"
)

// officialMigrations maps each official Navidrome migration that this fork renamed into its own
// sequence to the number the fork uses for it. Add an entry whenever an upstream merge renames a
// migration, otherwise official databases fail to upgrade.
var officialMigrations = map[int64]int64{
	20260612171826: 20270101010106,
	20260612222838: 20270101010107,
	20260618120509: 20270101010108,
	20260629123100: 20270101010109,
	20260702152457: 20270101010110,
	20260703013908: 20270101010111,
	20260712211040: 20270101010119,
	20260714120000: 20270101010120,
	20260714123822: 20270101010121,
	20260719005427: 20270101010122,
	20260720015443: 20270101010123,
	20260722023032: 20270101010124,
	20260810143445: 20270101010125,
	20260811023338: 20270101010126,
	20260815015320: 20270101010127,
	20260816180040: 20270101010128,
	20260818002312: 20270101010129,
	20260819204637: 20270101010130,
	20260822062750: 20270101010131,
	20260901225726: 20270101010132,
	20260922230428: 20270101010134,
	20260924010054: 20270101010135,
	20260929221042: 20270101010136,
	20261110010105: 20270101010137,
	20261124120000: 20270101010138,
	20261126010159: 20270101010139,
	20261127164354: 20270101010140,
}

// firstForkMigration is the oldest number among the fork's own migrations. Every official migration
// included in this version is older.
const firstForkMigration int64 = 20261231235959

// adoptOfficialMigrations records, under the fork's numbers, the migrations that official Navidrome
// already applied to this database, so they don't run a second time. It reports whether the database
// has been used by official Navidrome. If so, some fork migrations are older than the newest one
// recorded, and goose has to be told to apply them.
func adoptOfficialMigrations(ctx context.Context, db *sql.DB) (bool, error) {
	applied, err := appliedMigrations(ctx, db)
	if err != nil {
		return false, err
	}

	migrations, err := goose.CollectMigrations(migrationsFolder, 0, math.MaxInt64)
	if err != nil {
		return false, err
	}
	known := map[int64]bool{}
	for _, m := range migrations {
		known[m.Version] = true
	}

	newestOfficial := slices.Max(slices.Collect(maps.Keys(officialMigrations)))
	usedByFork := false
	var newer int64
	for version := range applied {
		switch {
		case !known[version] && version > newestOfficial:
			newer = max(newer, version)
		case known[version] && version >= firstForkMigration:
			usedByFork = true
		}
	}
	// Refuse before changing anything, so the database still works with official Navidrome
	if newer > 0 && !usedByFork {
		return false, fmt.Errorf("this database comes from a newer official Navidrome (migration %d) "+
			"than this version is based on, so it can't be used here", newer)
	}

	official := false
	var missing []int64
	for upstream, fork := range officialMigrations {
		if !applied[upstream] {
			continue
		}
		official = true
		if !applied[fork] {
			missing = append(missing, fork)
		}
	}
	if len(missing) == 0 {
		return official, nil
	}

	log.Info(ctx, "Adopting database from official Navidrome", "migrationsAlreadyApplied", len(missing))
	slices.Sort(missing)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	for _, version := range missing {
		_, err = tx.ExecContext(ctx, "INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, ?)", version, true)
		if err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

func appliedMigrations(ctx context.Context, db *sql.DB) (map[int64]bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT version_id FROM goose_db_version WHERE is_applied")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applied := map[int64]bool{}
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}
