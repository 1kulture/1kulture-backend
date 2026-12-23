package repositories

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type spyConnPool struct {
	execSQLs  []string
	querySQLs []string
}

func (s *spyConnPool) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return nil, nil
}

func (s *spyConnPool) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	s.execSQLs = append(s.execSQLs, query)
	return driverRowsAffected(1), nil
}

func (s *spyConnPool) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	s.querySQLs = append(s.querySQLs, query)
	return nil, gorm.ErrRecordNotFound
}

func (s *spyConnPool) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	s.querySQLs = append(s.querySQLs, query)
	return &sql.Row{}
}

func (s *spyConnPool) BeginTx(ctx context.Context, opt *sql.TxOptions) (gorm.ConnPool, error) {
	return s, nil
}

func (s *spyConnPool) Commit() error   { return nil }
func (s *spyConnPool) Rollback() error { return nil }

type driverRowsAffected int64

func (r driverRowsAffected) LastInsertId() (int64, error) { return 0, nil }
func (r driverRowsAffected) RowsAffected() (int64, error) { return int64(r), nil }

func newSpyPostgresDB(t *testing.T) (*gorm.DB, *spyConnPool) {
	t.Helper()
	spy := &spyConnPool{}
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 spy,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		SkipDefaultTransaction: true,
		NamingStrategy:         schema.NamingStrategy{IdentifierMaxLength: 63},
	})
	if err != nil {
		t.Fatalf("failed to open spy gorm db: %v", err)
	}
	return db, spy
}

func TestUniqueIndexedRepositories_HardDeleteOnCleanup(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()
	eid := uuid.New()
	cid := uuid.New()

	t.Run("user interests hard deletes before insert", func(t *testing.T) {
		db, spy := newSpyPostgresDB(t)
		repo := NewUserInterestRepository(db)
		_ = repo.ReplaceForUser(ctx, uid, []uuid.UUID{cid})
		joined := strings.Join(spy.execSQLs, "\n")
		if !strings.Contains(joined, `DELETE FROM "user_interests"`) || strings.Contains(joined, `SET "deleted_at"`) {
			t.Fatalf("expected hard DELETE FROM \"user_interests\" to avoid idx_user_interest conflict, got %v", spy.execSQLs)
		}
	})

	t.Run("event co-organizer, staff, and followers use hard delete", func(t *testing.T) {
		db, spy := newSpyPostgresDB(t)
		_ = NewEventCoOrganizerRepository(db).Delete(ctx, eid, uid)
		_ = NewEventStaffRepository(db).Delete(ctx, eid, uid)
		_ = NewEventFollowerRepository(db).Unfollow(ctx, eid, uid)
		_ = NewOrganizerFollowerRepository(db).Unfollow(ctx, eid, uid)
		_ = NewOrganizerCommissionOverrideRepository(db).Delete(ctx, uid)
		_ = NewSettingRepository(db).Delete(ctx, "k")
		_ = NewEventPartnershipConfigRepository(db).Delete(ctx, eid)

		wantTables := []string{
			`DELETE FROM "event_co_organizers"`,
			`DELETE FROM "event_staffs"`,
			`DELETE FROM "event_followers"`,
			`DELETE FROM "event_organizer_followers"`,
			`DELETE FROM "organizer_commission_overrides"`,
			`DELETE FROM "settings"`,
			`DELETE FROM "event_partnership_configs"`,
		}
		if len(spy.execSQLs) != len(wantTables) {
			t.Fatalf("expected %d deletes, got %d: %v", len(wantTables), len(spy.execSQLs), spy.execSQLs)
		}
		for i, want := range wantTables {
			if !strings.Contains(spy.execSQLs[i], want) {
				t.Fatalf("delete %d expected %q, got %q", i, want, spy.execSQLs[i])
			}
		}
	})

	t.Run("email lookups are case insensitive", func(t *testing.T) {
		db, spy := newSpyPostgresDB(t)
		_, _ = NewUserRepository(db).FindByEmail(ctx, "User@Example.com")
		_, _ = NewEmailVerificationRepository(db).FindByEmailAndCode(ctx, "User@Example.com", "1234")
		for _, q := range spy.querySQLs {
			if !strings.Contains(q, "LOWER(email) = LOWER(") {
				t.Fatalf("expected case-insensitive LOWER(email) query, got %q", q)
			}
		}
	})
}
