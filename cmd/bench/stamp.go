package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
)

// stamp records the template the databases were last reset from, and the
// databases that reset created. Anything else that recreates a database
// (the oracle run and the e2e reset disgo_app from other templates) gives it
// a new OID, so the stamp no longer matches and the next endpoint resets.
type stamp struct {
	Template string `json:"template"`
	OID      uint32 `json:"oid"`
	RefOID   uint32 `json:"ref_oid"`
	DisgoOID uint32 `json:"disgo_oid"`
	Native   bool   `json:"native"`
}

// sameStamp reports whether a recorded stamp still describes want: same
// template name, the template database was not rebuilt (same pg_database
// OID), and neither target database was recreated since.
func sameStamp(have, want stamp) bool {
	return want.OID != 0 && want.RefOID != 0 && want.DisgoOID != 0 && have == want
}

// databaseOIDs returns the pg_database OID of each name; 0 for a missing one.
func databaseOIDs(ctx context.Context, adminPG string, names ...string) ([]uint32, error) {
	conn, err := pgx.Connect(ctx, adminPG)
	if err != nil {
		return nil, fmt.Errorf("admin pg: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	oids := make([]uint32, len(names))
	for i, n := range names {
		err := conn.QueryRow(ctx, "SELECT oid FROM pg_database WHERE datname = $1", n).Scan(&oids[i])
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("database %s: %w", n, err)
		}
	}
	return oids, nil
}

// templateOID is the template database's current OID; 0 when missing.
func templateOID(ctx context.Context, adminPG, tpl string) (uint32, error) {
	oids, err := databaseOIDs(ctx, adminPG, tpl)
	if err != nil {
		return 0, err
	}
	return oids[0], nil
}

// currentStamp describes the databases as they are now.
func currentStamp(ctx context.Context, c *config, tpl string) (stamp, error) {
	oids, err := databaseOIDs(ctx, c.adminPG, tpl, c.refDB, c.disgoDB)
	if err != nil {
		return stamp{}, err
	}
	if oids[0] == 0 {
		return stamp{}, fmt.Errorf("template %s does not exist", tpl)
	}
	return stamp{Template: tpl, OID: oids[0], RefOID: oids[1], DisgoOID: oids[2], Native: c.native}, nil
}

func containerRunning(name string) bool {
	o, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", name).Output()
	return err == nil && strings.TrimSpace(string(o)) == "true"
}

// templateUnchanged reports whether the reset and restarts can be skipped:
// the databases are the ones the last reset created from this template
// (see stamp), and the containers are still up. Benchmarked endpoints are
// read-only GETs.
func templateUnchanged(ctx context.Context, c *config, tpl string) (bool, error) {
	want, err := currentStamp(ctx, c, tpl)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(c.stampFile)
	if err != nil {
		return false, nil
	}
	var have stamp
	if json.Unmarshal(b, &have) != nil || !sameStamp(have, want) {
		return false, nil
	}
	if !containerRunning(c.refContainer) || (!c.native && !containerRunning(c.disgoContainer)) {
		return false, nil
	}
	return true, nil
}

func saveStamp(c *config, s stamp) error {
	if err := os.MkdirAll(filepath.Dir(c.stampFile), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(c.stampFile, b, 0o644)
}
