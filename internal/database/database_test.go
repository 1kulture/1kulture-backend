package database

import (
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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
