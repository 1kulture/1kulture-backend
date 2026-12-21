package database

import (
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestPostgresConfig_DisablesPreparedStatementsForPoolers(t *testing.T) {
	dsn := "host=localhost port=6543 user=postgres password=secret dbname=1kulture sslmode=require TimeZone=UTC"

	dialector := newPostgresDialector(dsn)
	pgDialector, ok := dialector.(*postgres.Dialector)
	if !ok {
		t.Fatalf("expected *postgres.Dialector, got %T", dialector)
	}
	if !pgDialector.PreferSimpleProtocol {
		t.Fatalf("expected PreferSimpleProtocol=true to avoid SQLSTATE 42P05 on connection poolers")
	}

	gormCfg := newGormConfig("production")
	if gormCfg.PrepareStmt {
		t.Fatalf("expected PrepareStmt=false so GORM does not wrap ConnPool in PreparedStmtDB")
	}
	gormCfg.DisableAutomaticPing = true

	db, err := gorm.Open(dialector, gormCfg)
	if err != nil {
		t.Fatalf("gorm.Open failed: %v", err)
	}
	if _, isPrepared := db.ConnPool.(*gorm.PreparedStmtDB); isPrepared {
		t.Fatalf("expected ConnPool not to be *gorm.PreparedStmtDB")
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}

func TestAutoMigrate_SchemaSnapshotAndAllModelsParse(t *testing.T) {
	models := allModels()
	if len(models) != 46 {
		t.Fatalf("expected 46 registered models, got %d", len(models))
	}

	ns := schema.NamingStrategy{IdentifierMaxLength: 63}
	cacheStore := &sync.Map{}

	snap := &schemaSnapshot{
		tables:      make(map[string]bool),
		columns:     make(map[string]map[string]bool),
		columnTypes: make(map[string]map[string]string),
		indexes:     make(map[string]map[string]bool),
		constraints: make(map[string]map[string]bool),
	}

	var parsed []*schema.Schema
	for _, m := range models {
		s, err := schema.Parse(m, cacheStore, ns)
		if err != nil {
			t.Fatalf("schema.Parse(%T) failed: %v", m, err)
		}
		parsed = append(parsed, s)

		snap.tables[s.Table] = true
		snap.columns[s.Table] = make(map[string]bool)
		snap.indexes[s.Table] = make(map[string]bool)
		snap.constraints[s.Table] = make(map[string]bool)

		for _, dbName := range s.DBNames {
			snap.columns[s.Table][dbName] = true
		}
		for _, idx := range s.ParseIndexes() {
			snap.indexes[s.Table][idx.Name] = true
		}
		for _, chk := range s.ParseCheckConstraints() {
			snap.constraints[s.Table][chk.Name] = true
		}
		for _, rel := range s.Relationships.Relations {
			if c := rel.ParseConstraint(); c != nil && c.Schema == s {
				snap.constraints[s.Table][c.Name] = true
			}
			if rel.JoinTable != nil {
				snap.tables[rel.JoinTable.Table] = true
			}
		}
	}

	// Complete snapshot -> every model is up to date.
	for _, s := range parsed {
		if modelNeedsMigration(s, snap, false) {
			t.Fatalf("expected %s not to need migration when full snapshot matches", s.Table)
		}
	}

	// Removing a table triggers migration.
	delete(snap.tables, "withdrawal_requests")
	if !modelNeedsMigration(parsed[len(parsed)-1], snap, false) {
		t.Fatalf("expected missing table to trigger migration")
	}
	snap.tables["withdrawal_requests"] = true

	// Removing an index triggers migration.
	firstIdx := parsed[0].ParseIndexes()[0]
	delete(snap.indexes[parsed[0].Table], firstIdx.Name)
	if !modelNeedsMigration(parsed[0], snap, false) {
		t.Fatalf("expected missing index %s on %s to trigger migration", firstIdx.Name, parsed[0].Table)
	}

	// tokenNeedsText skips ALTER TABLE only when already 'text'.
	snap.columnTypes["refresh_tokens"] = map[string]string{"token": "text"}
	if tokenNeedsText(snap, "refresh_tokens", "token") {
		t.Fatalf("expected refresh_tokens.token with data_type=text to be skipped")
	}
	snap.columnTypes["refresh_tokens"] = map[string]string{"token": "character varying"}
	if !tokenNeedsText(snap, "refresh_tokens", "token") {
		t.Fatalf("expected refresh_tokens.token with data_type=character varying to require ALTER")
	}
}
