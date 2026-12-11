package auth

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ── Lightweight In-Memory SQL Driver for GORM Handler Tests ────────────────

var (
	maDriverOnce sync.Once
	maStoreSeq   atomic.Int64
	maStores     sync.Map // dsn -> *maMemStore
)

type maMerchantRow struct {
	UserID     uuid.UUID
	Status     string
	IsVerified bool
	DeletedAt  *time.Time
}

type maDriverRow struct {
	UserID     uuid.UUID
	IsVerified bool
	DeletedAt  *time.Time
}

type maMemStore struct {
	mu        sync.Mutex
	users     map[uuid.UUID]*models.User
	roles     []*UserActiveRole
	links     []*LinkedAccount
	merchants []maMerchantRow
	drivers   []maDriverRow
	sessions  []*models.UserSession
}

func newMAMemStore() *maMemStore {
	return &maMemStore{
		users: make(map[uuid.UUID]*models.User),
	}
}

func openMAMemGormDB(t *testing.T, store *maMemStore) *gorm.DB {
	t.Helper()
	maDriverOnce.Do(func() {
		sql.Register("ma_mem_pg", &maMemDriver{})
	})
	dsn := fmt.Sprintf("ma_store_%d", maStoreSeq.Add(1))
	maStores.Store(dsn, store)
	t.Cleanup(func() { maStores.Delete(dsn) })

	sqlDB, err := sql.Open("ma_mem_pg", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
		WithoutReturning:     true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return gdb
}

type maMemDriver struct{}

func (d *maMemDriver) Open(name string) (driver.Conn, error) {
	val, ok := maStores.Load(name)
	if !ok {
		return nil, fmt.Errorf("unknown test store %s", name)
	}
	return &maMemConn{store: val.(*maMemStore)}, nil
}

type maMemConn struct{ store *maMemStore }
type maMemTx struct{}
type maMemResult struct{ rows int64 }

func (r maMemResult) LastInsertId() (int64, error) { return 1, nil }
func (r maMemResult) RowsAffected() (int64, error) { return r.rows, nil }

func (maMemTx) Commit() error   { return nil }
func (maMemTx) Rollback() error { return nil }

func (c *maMemConn) CheckNamedValue(nv *driver.NamedValue) error {
	return nil
}

func (c *maMemConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *maMemConn) Close() error                        { return nil }
func (c *maMemConn) Begin() (driver.Tx, error)           { return maMemTx{}, nil }
func (c *maMemConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return maMemTx{}, nil
}

func normalizeSQL(q string) string {
	return strings.Join(strings.Fields(strings.ToLower(q)), " ")
}

func parseUUIDArg(v interface{}) uuid.UUID {
	switch x := v.(type) {
	case uuid.UUID:
		return x
	case string:
		id, _ := uuid.Parse(x)
		return id
	case []byte:
		if len(x) == 16 {
			var id uuid.UUID
			copy(id[:], x)
			return id
		}
		id, _ := uuid.Parse(string(x))
		return id
	}
	return uuid.Nil
}

func parseStrArg(v interface{}) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return fmt.Sprint(x)
	}
}

func parseStrPtrArg(v interface{}) *string {
	if v == nil {
		return nil
	}
	if p, ok := v.(*string); ok {
		return p
	}
	s := parseStrArg(v)
	return &s
}

func parseTimeArg(v interface{}) time.Time {
	switch x := v.(type) {
	case time.Time:
		return x
	case *time.Time:
		if x != nil {
			return *x
		}
	}
	return time.Now().UTC()
}

func (c *maMemConn) insertUserFromSQL(nq string, vals []interface{}) (*models.User, error) {
	re := regexp.MustCompile(`\(([^)]+)\)\s+values`)
	m := re.FindStringSubmatch(nq)
	if len(m) < 2 {
		return nil, fmt.Errorf("cannot parse users insert: %s", nq)
	}
	cols := strings.Split(m[1], ",")
	now := time.Now().UTC()
	u := &models.User{ID: uuid.New(), Status: StatusActive, Role: RoleCustomer, CreatedAt: now, UpdatedAt: now}
	for i, col := range cols {
		col = strings.Trim(strings.TrimSpace(col), `"`)
		if i >= len(vals) {
			break
		}
		v := vals[i]
		switch col {
		case "id":
			if id := parseUUIDArg(v); id != uuid.Nil {
				u.ID = id
			}
		case "phone":
			u.Phone = parseStrArg(v)
		case "email":
			u.Email = parseStrPtrArg(v)
		case "password_hash":
			u.PasswordHash = parseStrArg(v)
		case "full_name":
			u.FullName = parseStrArg(v)
		case "avatar_url":
			u.AvatarURL = parseStrPtrArg(v)
		case "locale":
			u.Locale = parseStrArg(v)
		case "country_code":
			u.CountryCode = parseStrArg(v)
		case "currency":
			u.Currency = parseStrArg(v)
		case "timezone":
			u.Timezone = parseStrArg(v)
		case "role":
			u.Role = parseStrArg(v)
		case "status":
			u.Status = parseStrArg(v)
		case "email_verified":
			u.EmailVerified, _ = v.(bool)
		case "phone_verified":
			u.PhoneVerified, _ = v.(bool)
		}
	}
	for _, existing := range c.store.users {
		if existing.Phone == u.Phone {
			return nil, errors.New(`duplicate key value violates unique constraint "users_phone_key"`)
		}
		if u.Email != nil && existing.Email != nil && strings.EqualFold(*u.Email, *existing.Email) {
			return nil, errors.New(`duplicate key value violates unique constraint "users_email_key"`)
		}
	}
	c.store.users[u.ID] = u
	return u, nil
}

func (c *maMemConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.store.mu.Lock()
	defer c.store.mu.Unlock()

	vals := make([]interface{}, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	nq := normalizeSQL(query)

	switch {
	case strings.HasPrefix(nq, "insert into user_active_roles"):
		var id uuid.UUID
		var uid uuid.UUID
		var role string
		var isActive bool
		var approvedAt *time.Time
		now := time.Now().UTC()
		if strings.Contains(nq, "(id, user_id, role, is_active, applied_at, approved_at, created_at)") {
			id = parseUUIDArg(vals[0])
			uid = parseUUIDArg(vals[1])
			role = parseStrArg(vals[2])
			isActive = !strings.Contains(nq, "false, now(), null")
			if isActive {
				approvedAt = &now
			}
		} else {
			id = uuid.New()
			uid = parseUUIDArg(vals[0])
			role = parseStrArg(vals[1])
			isActive = true
			approvedAt = &now
		}
		var existing *UserActiveRole
		for _, r := range c.store.roles {
			if r.UserID == uid && r.Role == role {
				existing = r
				break
			}
		}
		if existing != nil {
			if strings.Contains(nq, "do update") {
				existing.IsActive = true
				if existing.ApprovedAt == nil {
					existing.ApprovedAt = &now
				}
			}
			return driver.RowsAffected(1), nil
		}
		c.store.roles = append(c.store.roles, &UserActiveRole{
			ID:         id,
			UserID:     uid,
			Role:       role,
			IsActive:   isActive,
			AppliedAt:  now,
			ApprovedAt: approvedAt,
			CreatedAt:  now,
		})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(nq, "update user_active_roles"):
		id := parseUUIDArg(vals[0])
		now := time.Now().UTC()
		var affected int64
		for _, r := range c.store.roles {
			if r.ID != id {
				continue
			}
			if strings.Contains(nq, "set is_active = true") {
				r.IsActive = true
				if r.ApprovedAt == nil {
					r.ApprovedAt = &now
				}
				affected++
			} else if strings.Contains(nq, "set is_active = false") && r.ApprovedAt == nil {
				r.IsActive = false
				affected++
			}
		}
		return driver.RowsAffected(affected), nil

	case strings.HasPrefix(nq, `insert into "users"`) || strings.HasPrefix(nq, "insert into users"):
		if _, err := c.insertUserFromSQL(nq, vals); err != nil {
			return nil, err
		}
		return maMemResult{rows: 1}, nil

	case strings.HasPrefix(nq, "update users set role ="):
		role := parseStrArg(vals[0])
		uid := parseUUIDArg(vals[1])
		if u, ok := c.store.users[uid]; ok {
			u.Role = role
			u.UpdatedAt = time.Now().UTC()
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(nq, "update users set phone_verified = true"):
		uid := parseUUIDArg(vals[0])
		if u, ok := c.store.users[uid]; ok {
			u.PhoneVerified = true
			u.UpdatedAt = time.Now().UTC()
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(nq, "insert into linked_accounts"):
		link := &LinkedAccount{
			ID:            parseUUIDArg(vals[0]),
			PrimaryUserID: parseUUIDArg(vals[1]),
			LinkedUserID:  parseUUIDArg(vals[2]),
			LinkType:      parseStrArg(vals[3]),
			Label:         parseStrPtrArg(vals[4]),
			LinkedAt:      parseTimeArg(vals[5]),
			IsActive:      true,
		}
		if uid := parseUUIDArg(vals[6]); uid != uuid.Nil {
			link.LinkedBy = &uid
		}
		for _, ex := range c.store.links {
			if ex.PrimaryUserID == link.PrimaryUserID && ex.LinkedUserID == link.LinkedUserID {
				return nil, errors.New(`duplicate key value violates unique constraint "linked_accounts_primary_user_id_linked_user_id_key"`)
			}
		}
		c.store.links = append(c.store.links, link)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(nq, "update linked_accounts set is_active = true"):
		linkType := parseStrArg(vals[0])
		label := parseStrPtrArg(vals[1])
		linkedAt := parseTimeArg(vals[2])
		linkedBy := parseUUIDArg(vals[3])
		id := parseUUIDArg(vals[4])
		for _, l := range c.store.links {
			if l.ID == id {
				l.IsActive = true
				l.LinkType = linkType
				l.Label = label
				l.LinkedAt = linkedAt
				l.LinkedBy = &linkedBy
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(nq, "update linked_accounts set is_active = false"):
		linkID := parseUUIDArg(vals[0])
		uid1 := parseUUIDArg(vals[1])
		uid2 := parseUUIDArg(vals[2])
		for _, l := range c.store.links {
			if l.ID == linkID && (l.PrimaryUserID == uid1 || l.LinkedUserID == uid2) {
				l.IsActive = false
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil
	}

	return nil, fmt.Errorf("unhandled Exec SQL in test driver: %s", query)
}

func (c *maMemConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.store.mu.Lock()
	defer c.store.mu.Unlock()

	vals := make([]interface{}, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	nq := normalizeSQL(query)

	switch {
	case strings.Contains(nq, "select version()"):
		return &maMemRows{cols: []string{"version"}, rows: [][]driver.Value{{"PostgreSQL 16.0"}}}, nil

	case strings.HasPrefix(nq, `insert into "users"`) || strings.HasPrefix(nq, "insert into users"):
		u, err := c.insertUserFromSQL(nq, vals)
		if err != nil {
			return nil, err
		}
		retCols := []string{"id", "created_at", "updated_at"}
		if idx := strings.Index(nq, "returning "); idx >= 0 {
			rawRet := strings.Split(nq[idx+len("returning "):], ",")
			retCols = make([]string, 0, len(rawRet))
			for _, rc := range rawRet {
				retCols = append(retCols, strings.Trim(strings.TrimSpace(rc), `"`))
			}
		}
		row := make([]driver.Value, len(retCols))
		for i, rc := range retCols {
			switch rc {
			case "id":
				row[i] = u.ID.String()
			case "created_at":
				row[i] = u.CreatedAt
			case "updated_at":
				row[i] = u.UpdatedAt
			default:
				row[i] = nil
			}
		}
		return &maMemRows{cols: retCols, rows: [][]driver.Value{row}}, nil

	case strings.Contains(nq, "select role, is_active, (approved_at is not null) as is_approved from user_active_roles"):
		uid := parseUUIDArg(vals[0])
		var rows [][]driver.Value
		for _, r := range c.store.roles {
			if r.UserID == uid {
				rows = append(rows, []driver.Value{r.Role, r.IsActive, r.ApprovedAt != nil})
			}
		}
		return &maMemRows{cols: []string{"role", "is_active", "is_approved"}, rows: rows}, nil

	case strings.Contains(nq, "from user_active_roles") && strings.Contains(nq, "approved_at, approved_by"):
		uid := parseUUIDArg(vals[0])
		var targetRole string
		hasRoleFilter := strings.Contains(nq, "and role =")
		if hasRoleFilter {
			targetRole = parseStrArg(vals[1])
		}
		var rows [][]driver.Value
		for _, r := range c.store.roles {
			if r.UserID != uid {
				continue
			}
			if hasRoleFilter && r.Role != targetRole {
				continue
			}
			var appAt interface{}
			if r.ApprovedAt != nil {
				appAt = *r.ApprovedAt
			}
			var appBy interface{}
			if r.ApprovedBy != nil {
				appBy = r.ApprovedBy.String()
			}
			rows = append(rows, []driver.Value{
				r.ID.String(), r.UserID.String(), r.Role, r.IsActive, r.AppliedAt, appAt, appBy, r.CreatedAt,
			})
		}
		return &maMemRows{
			cols: []string{"id", "user_id", "role", "is_active", "applied_at", "approved_at", "approved_by", "created_at"},
			rows: rows,
		}, nil

	case strings.Contains(nq, "select count(*) from user_active_roles") && strings.Contains(nq, "role ="):
		uid := parseUUIDArg(vals[0])
		role := parseStrArg(vals[1])
		var cnt int64
		for _, r := range c.store.roles {
			if r.UserID == uid && r.Role == role && r.IsActive && r.ApprovedAt != nil {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(nq, "select count(*) from user_active_roles") && strings.Contains(nq, "in ('admin', 'super_admin')"):
		uid := parseUUIDArg(vals[0])
		var cnt int64
		for _, r := range c.store.roles {
			if r.UserID == uid && r.IsActive && (r.Role == RoleAdmin || r.Role == RoleSuperAdmin) {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(nq, "select user_id, role from user_active_roles"):
		idSet := make(map[uuid.UUID]bool, len(vals))
		for _, v := range vals {
			idSet[parseUUIDArg(v)] = true
		}
		var rows [][]driver.Value
		for _, r := range c.store.roles {
			if idSet[r.UserID] && r.IsActive && r.ApprovedAt != nil {
				rows = append(rows, []driver.Value{r.UserID.String(), r.Role})
			}
		}
		return &maMemRows{cols: []string{"user_id", "role"}, rows: rows}, nil

	case strings.Contains(nq, "select count(*) from merchants"):
		uid := parseUUIDArg(vals[0])
		var cnt int64
		for _, m := range c.store.merchants {
			if m.UserID == uid && m.DeletedAt == nil && (m.Status == "active" || m.IsVerified) {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(nq, "select count(*) from drivers"):
		uid := parseUUIDArg(vals[0])
		var cnt int64
		for _, d := range c.store.drivers {
			if d.UserID == uid && d.DeletedAt == nil && d.IsVerified {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(nq, "select role, status from users"):
		uid := parseUUIDArg(vals[0])
		var rows [][]driver.Value
		if u, ok := c.store.users[uid]; ok && u.DeletedAt == nil {
			rows = append(rows, []driver.Value{u.Role, u.Status})
		}
		return &maMemRows{cols: []string{"role", "status"}, rows: rows}, nil

	case strings.Contains(nq, "select phone from users"):
		uid := parseUUIDArg(vals[0])
		var rows [][]driver.Value
		if u, ok := c.store.users[uid]; ok && u.DeletedAt == nil {
			rows = append(rows, []driver.Value{u.Phone})
		}
		return &maMemRows{cols: []string{"phone"}, rows: rows}, nil

	case strings.Contains(nq, "select status, deleted_at from users"):
		uid := parseUUIDArg(vals[0])
		var rows [][]driver.Value
		if u, ok := c.store.users[uid]; ok {
			var del interface{}
			if u.DeletedAt != nil {
				del = *u.DeletedAt
			}
			rows = append(rows, []driver.Value{u.Status, del})
		}
		return &maMemRows{cols: []string{"status", "deleted_at"}, rows: rows}, nil

	case strings.Contains(nq, "select count(*) from users where lower(email)"):
		email := strings.ToLower(parseStrArg(vals[0]))
		var cnt int64
		for _, u := range c.store.users {
			if u.Email != nil && strings.ToLower(*u.Email) == email {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(nq, `from "users"`) && strings.Contains(nq, "phone in"):
		pSet := make(map[string]bool, len(vals))
		for _, v := range vals {
			pSet[parseStrArg(v)] = true
		}
		var rows [][]driver.Value
		for _, u := range c.store.users {
			if pSet[u.Phone] {
				var email interface{}
				if u.Email != nil {
					email = *u.Email
				}
				var avatar interface{}
				if u.AvatarURL != nil {
					avatar = *u.AvatarURL
				}
				var del interface{}
				if u.DeletedAt != nil {
					del = *u.DeletedAt
				}
				rows = append(rows, []driver.Value{
					u.ID.String(), u.Phone, email, u.PasswordHash, u.FullName, avatar,
					u.Locale, u.CountryCode, u.Currency, u.Timezone, u.Role, u.Status,
					u.EmailVerified, u.PhoneVerified, u.CreatedAt, u.UpdatedAt, del,
				})
				break
			}
		}
		return &maMemRows{
			cols: []string{
				"id", "phone", "email", "password_hash", "full_name", "avatar_url",
				"locale", "country_code", "currency", "timezone", "role", "status",
				"email_verified", "phone_verified", "created_at", "updated_at", "deleted_at",
			},
			rows: rows,
		}, nil

	case strings.Contains(nq, "from linked_accounts la"):
		uid := parseUUIDArg(vals[0])
		type item struct {
			row  []driver.Value
			name string
		}
		var collected []item
		for _, l := range c.store.links {
			if !l.IsActive {
				continue
			}
			var otherID uuid.UUID
			if l.PrimaryUserID == uid {
				otherID = l.LinkedUserID
			} else if l.LinkedUserID == uid {
				otherID = l.PrimaryUserID
			} else {
				continue
			}
			u, ok := c.store.users[otherID]
			if !ok || u.DeletedAt != nil {
				continue
			}
			var avatar, label interface{}
			if u.AvatarURL != nil {
				avatar = *u.AvatarURL
			}
			if l.Label != nil {
				label = *l.Label
			}
			collected = append(collected, item{
				name: u.FullName,
				row: []driver.Value{
					l.ID.String(), u.ID.String(), u.FullName, u.Phone, u.Role, avatar, label, l.LinkType,
				},
			})
		}
		sort.Slice(collected, func(i, j int) bool { return collected[i].name < collected[j].name })
		rows := make([][]driver.Value, len(collected))
		for i, cItem := range collected {
			rows[i] = cItem.row
		}
		return &maMemRows{
			cols: []string{"id", "user_id", "full_name", "phone", "role", "avatar_url", "label", "link_type"},
			rows: rows,
		}, nil

	case strings.Contains(nq, "from linked_accounts") && strings.Contains(nq, "select id, primary_user_id"):
		a1 := parseUUIDArg(vals[0])
		a2 := parseUUIDArg(vals[1])
		var rows [][]driver.Value
		for _, l := range c.store.links {
			if (l.PrimaryUserID == a1 && l.LinkedUserID == a2) || (l.PrimaryUserID == a2 && l.LinkedUserID == a1) {
				var lbl, by interface{}
				if l.Label != nil {
					lbl = *l.Label
				}
				if l.LinkedBy != nil {
					by = l.LinkedBy.String()
				}
				rows = append(rows, []driver.Value{
					l.ID.String(), l.PrimaryUserID.String(), l.LinkedUserID.String(),
					l.LinkType, lbl, l.LinkedAt, by, l.IsActive,
				})
				break
			}
		}
		return &maMemRows{
			cols: []string{"id", "primary_user_id", "linked_user_id", "link_type", "label", "linked_at", "linked_by", "is_active"},
			rows: rows,
		}, nil

	case strings.Contains(nq, "select count(*) from linked_accounts"):
		a1 := parseUUIDArg(vals[0])
		a2 := parseUUIDArg(vals[1])
		var cnt int64
		for _, l := range c.store.links {
			if l.IsActive && ((l.PrimaryUserID == a1 && l.LinkedUserID == a2) || (l.PrimaryUserID == a2 && l.LinkedUserID == a1)) {
				cnt++
			}
		}
		return &maMemRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil
	}

	return nil, fmt.Errorf("unhandled Query SQL in test driver: %s", query)
}

type maMemRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *maMemRows) Columns() []string { return r.cols }
func (r *maMemRows) Close() error      { return nil }
func (r *maMemRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

// ── Shared Test Repo backed by maMemStore ──────────────────────────────────

type maTestRepo struct {
	UserRepository
	store *maMemStore
	db    *gorm.DB
}

func (r *maTestRepo) Create(_ context.Context, u *models.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	for _, ex := range r.store.users {
		if ex.Phone == u.Phone {
			return errors.New(`duplicate key value violates unique constraint "users_phone_key"`)
		}
		if u.Email != nil && *u.Email != "" && ex.Email != nil && strings.EqualFold(*ex.Email, *u.Email) {
			return errors.New(`duplicate key value violates unique constraint "users_email_key"`)
		}
	}
	copied := *u
	r.store.users[u.ID] = &copied
	return nil
}

func (r *maTestRepo) FindByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if u, ok := r.store.users[id]; ok {
		copied := *u
		return &copied, nil
	}
	return nil, nil
}

func (r *maTestRepo) FindByPhone(_ context.Context, rawPhone string) (*models.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	variants := phone.LookupVariants(rawPhone)
	vset := make(map[string]bool, len(variants))
	for _, v := range variants {
		vset[v] = true
	}
	for _, u := range r.store.users {
		if vset[u.Phone] {
			copied := *u
			return &copied, nil
		}
	}
	return nil, nil
}

func (r *maTestRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	clean := strings.ToLower(strings.TrimSpace(email))
	for _, u := range r.store.users {
		if u.Email != nil && strings.ToLower(*u.Email) == clean {
			copied := *u
			return &copied, nil
		}
	}
	return nil, nil
}

func (r *maTestRepo) Update(_ context.Context, u *models.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	copied := *u
	r.store.users[u.ID] = &copied
	return nil
}

func (r *maTestRepo) SaveSession(_ context.Context, session *models.UserSession) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.sessions = append(r.store.sessions, session)
	return nil
}

func (r *maTestRepo) DB() *gorm.DB { return r.db }

type maTestEnv struct {
	store   *maMemStore
	db      *gorm.DB
	mr      *miniredis.Miniredis
	rdb     *redis.Client
	repo    *maTestRepo
	svc     *authService
	handler *AuthHandler
	router  chi.Router
}

func newMATestEnv(t *testing.T, appEnv string) *maTestEnv {
	t.Helper()
	store := newMAMemStore()
	db := openMAMemGormDB(t, store)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	repo := &maTestRepo{store: store, db: db}
	cfg := &config.Config{
		AppName:          "KaziTest",
		AppEnv:           appEnv,
		JWTAccessSecret:  "test-access-secret-32-bytes-long!",
		JWTRefreshSecret: "test-refresh-secret-32-bytes-long!",
	}
	svc := &authService{
		repo:     repo,
		rdb:      rdb,
		profiles: &memProfileCache{m: map[uuid.UUID]*UserPublicResponse{}},
		cfg:      cfg,
	}
	handler := NewAuthHandler(svc, appEnv)

	r := chi.NewRouter()
	passThroughAuth := func(next http.Handler) http.Handler {
		return next
	}
	handler.RegisterMultiAccountRoutes(r, passThroughAuth)

	return &maTestEnv{
		store:   store,
		db:      db,
		mr:      mr,
		rdb:     rdb,
		repo:    repo,
		svc:     svc,
		handler: handler,
		router:  r,
	}
}

func (e *maTestEnv) seedUser(t *testing.T, fullName, phoneNum, password, role, status string) *models.User {
	t.Helper()
	hashStr := ""
	if password != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		hashStr = string(h)
	}
	u := &models.User{
		ID:            uuid.New(),
		FullName:      fullName,
		Phone:         phoneNum,
		PasswordHash:  hashStr,
		CountryCode:   "BD",
		Currency:      "BDT",
		Timezone:      "Asia/Dhaka",
		Role:          role,
		Status:        status,
		PhoneVerified: true,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
	e.store.mu.Lock()
	e.store.users[u.ID] = u
	e.store.mu.Unlock()
	return u
}

func (e *maTestEnv) seedActiveRole(userID uuid.UUID, role string, isActive bool, approved bool) {
	now := time.Now().UTC()
	var appAt *time.Time
	if approved {
		appAt = &now
	}
	e.store.mu.Lock()
	defer e.store.mu.Unlock()
	e.store.roles = append(e.store.roles, &UserActiveRole{
		ID:         uuid.New(),
		UserID:     userID,
		Role:       role,
		IsActive:   isActive,
		AppliedAt:  now,
		ApprovedAt: appAt,
		CreatedAt:  now,
	})
}

func (e *maTestEnv) callAs(userID uuid.UUID, role, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if userID != uuid.Nil {
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
		if role != "" {
			ctx = context.WithValue(ctx, middleware.UserRoleKey, role)
		}
		req = req.WithContext(ctx)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) (bool, string, map[string]interface{}) {
	t.Helper()
	var raw struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
		Error   json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("failed to decode JSON response (%d): %v | body=%s", rec.Code, err, rec.Body.String())
	}
	out := map[string]interface{}{}
	if len(raw.Data) > 0 && string(raw.Data) != "null" {
		_ = json.Unmarshal(raw.Data, &out)
	}
	if len(raw.Error) > 0 && string(raw.Error) != "null" {
		var errMap map[string]interface{}
		if json.Unmarshal(raw.Error, &errMap) == nil {
			out["_error"] = errMap
		}
	}
	return raw.Success, raw.Message, out
}

// ── Tests ──────────────────────────────────────────────────────────────────

func TestMultiAccount_UnauthenticatedReturns401(t *testing.T) {
	env := newMATestEnv(t, "development")
	endpoints := []struct {
		method string
		path   string
		body   interface{}
	}{
		{http.MethodGet, "/auth/roles", nil},
		{http.MethodPost, "/auth/roles/switch", map[string]string{"role": "customer"}},
		{http.MethodPost, "/auth/roles/add", map[string]string{"role": "driver"}},
		{http.MethodGet, "/auth/accounts", nil},
		{http.MethodPost, "/auth/accounts/link", map[string]string{"phone": "+8801711111111", "password": "secret"}},
		{http.MethodPost, "/auth/accounts/send-otp", map[string]string{"phone": "+8801711111111"}},
		{http.MethodPost, "/auth/accounts/create-otp", map[string]string{"phone": "+8801711111111", "otp_code": "123456"}},
		{http.MethodPost, "/auth/accounts/register-sub", map[string]string{"phone": "+8801711111111", "password": "secret"}},
		{http.MethodPost, "/auth/accounts/switch", map[string]string{"user_id": uuid.NewString()}},
		{http.MethodDelete, "/auth/accounts/" + uuid.NewString(), nil},
	}

	for _, ep := range endpoints {
		rec := env.callAs(uuid.Nil, "", ep.method, ep.path, ep.body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without userID: got %d, want 401 (body: %s)", ep.method, ep.path, rec.Code, rec.Body.String())
		}
	}
}

func TestMultiAccount_ListMyRolesFallbackWithoutDB(t *testing.T) {
	repo := newMockUserRepo()
	uid := uuid.New()
	repo.usersByID[uid] = &models.User{
		ID:       uid,
		FullName: "No DB User",
		Phone:    "+8801711000001",
		Role:     RoleMerchant,
		Status:   StatusActive,
	}
	svc := newTestAuthService(repo)
	h := NewAuthHandler(svc, "development")

	req := httptest.NewRequest(http.MethodGet, "/auth/roles", nil)
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, uid))
	rec := httptest.NewRecorder()
	h.ListMyRoles(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 fallback when DB is nil, got %d (%s)", rec.Code, rec.Body.String())
	}
	ok, _, data := decodeEnvelope(t, rec)
	if !ok || data["current_role"] != RoleMerchant {
		t.Fatalf("unexpected fallback response: ok=%v data=%+v", ok, data)
	}
}

func TestMultiAccount_SeedCustomerRoleAndPublicVisibility(t *testing.T) {
	env := newMATestEnv(t, "development")
	ctx := context.Background()

	// 1. Register seeds customer role in user_active_roles
	regRes, err := env.svc.Register(ctx, &RegisterRequest{
		FullName: "Reg Customer",
		Phone:    "+8801711111112",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if len(regRes.User.AvailableRoles) != 1 || regRes.User.AvailableRoles[0] != RoleCustomer {
		t.Fatalf("expected available_roles=[customer], got %+v", regRes.User.AvailableRoles)
	}
	if len(regRes.User.PendingRoles) != 0 {
		t.Fatalf("expected empty pending_roles, got %+v", regRes.User.PendingRoles)
	}

	// 2. VerifyOTP auto-create seeds customer role
	_, err = env.svc.SendOTP(ctx, "+8801711111113")
	if err != nil {
		t.Fatalf("SendOTP failed: %v", err)
	}
	otpRes, err := env.svc.VerifyOTP(ctx, &VerifyOTPRequest{Phone: "+8801711111113", Code: "123456"}, "ua", "127.0.0.1")
	if err != nil {
		t.Fatalf("VerifyOTP failed: %v", err)
	}
	if len(otpRes.User.AvailableRoles) != 1 || otpRes.User.AvailableRoles[0] != RoleCustomer {
		t.Fatalf("expected VerifyOTP available_roles=[customer], got %+v", otpRes.User.AvailableRoles)
	}

	// 3. LoginWithGoogle new user seeds customer role (using verified token stub)
	origVerify := verifyGoogleTokenFn
	env.svc.cfg.GoogleClientID = "test-google-client-id"
	verifyGoogleTokenFn = func(_ context.Context, _ string) (*GoogleTokenInfo, error) {
		return &GoogleTokenInfo{
			Email:         "google_multi@kazi.local",
			EmailVerified: "true",
			Name:          "Google Customer",
			Audience:      env.svc.cfg.GoogleClientID,
		}, nil
	}
	defer func() { verifyGoogleTokenFn = origVerify }()

	gRes, err := env.svc.LoginWithGoogle(ctx, &GoogleLoginRequest{
		IDToken:  "verified-test-id-token",
		Email:    "google_multi@kazi.local",
		FullName: "Google Customer",
	}, "ua", "127.0.0.1")
	if err != nil {
		t.Fatalf("LoginWithGoogle failed: %v", err)
	}
	if len(gRes.User.AvailableRoles) != 1 || gRes.User.AvailableRoles[0] != RoleCustomer {
		t.Fatalf("expected LoginWithGoogle available_roles=[customer], got %+v", gRes.User.AvailableRoles)
	}

	// 4. Unapproved roles (is_active=false OR approved_at=NULL) never leak into AvailableRoles
	env.seedActiveRole(regRes.User.ID, RoleDriver, false, false)  // inactive & unapproved
	env.seedActiveRole(regRes.User.ID, RoleMerchant, true, false) // active flag but unapproved!
	env.svc.InvalidateProfile(ctx, regRes.User.ID)

	prof, err := env.svc.GetProfile(ctx, regRes.User.ID)
	if err != nil {
		t.Fatalf("GetProfile failed: %v", err)
	}
	if len(prof.AvailableRoles) != 1 || prof.AvailableRoles[0] != RoleCustomer {
		t.Fatalf("unapproved role leaked into AvailableRoles: %+v", prof.AvailableRoles)
	}
	if len(prof.PendingRoles) != 2 {
		t.Fatalf("expected 2 pending_roles (driver, merchant), got %+v", prof.PendingRoles)
	}
}

func TestMultiAccount_RoleNormalizationAddAndSwitchSecurity(t *testing.T) {
	env := newMATestEnv(t, "development")
	if got := normalizeRoleInput("  RIDER "); got != RoleDriver {
		t.Fatalf("normalizeRoleInput('  RIDER ') = %q, want %q", got, RoleDriver)
	}

	cust := env.seedUser(t, "Rider Applicant", "+8801722222221", "pass123", RoleCustomer, StatusActive)
	env.seedActiveRole(cust.ID, RoleCustomer, true, true)

	// Invalid role application rejected
	badRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/add", map[string]string{"role": "admin"})
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 applying for admin role, got %d", badRec.Code)
	}

	// Applying as "rider" normalizes to "driver" and creates unapproved inactive row (pending_onboarding)
	addRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/add", map[string]string{"role": "rider"})
	if addRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on AddRole(rider), got %d: %s", addRec.Code, addRec.Body.String())
	}
	ok, _, addData := decodeEnvelope(t, addRec)
	if !ok || addData["role"] != RoleDriver || addData["status"] != "pending_onboarding" {
		t.Fatalf("unexpected AddRole response: ok=%v data=%+v", ok, addData)
	}

	// Verify DB row is is_active=false, approved_at=nil
	var driverRole *UserActiveRole
	for _, r := range env.store.roles {
		if r.UserID == cust.ID && r.Role == RoleDriver {
			driverRole = r
		}
	}
	if driverRole == nil || driverRole.IsActive || driverRole.ApprovedAt != nil {
		t.Fatalf("expected unapproved inactive driver row, got %+v", driverRole)
	}

	// Refusal to switch into unapproved driver (both "rider" and "driver")
	for _, attempt := range []string{"rider", "driver", "merchant"} {
		swRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/switch", map[string]string{"role": attempt})
		if swRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 switching to unapproved role %q, got %d (%s)", attempt, swRec.Code, swRec.Body.String())
		}
	}

	// ListMyRoles shows active customer + pending driver with explicit status
	listRec := env.callAs(cust.ID, cust.Role, http.MethodGet, "/auth/roles", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("ListMyRoles failed (%d): %s", listRec.Code, listRec.Body.String())
	}
	_, _, listData := decodeEnvelope(t, listRec)
	if listData["current_role"] != RoleCustomer {
		t.Fatalf("expected current_role=customer, got %v", listData["current_role"])
	}
	rawRoles, _ := listData["roles"].([]interface{})
	statusByRole := map[string]string{}
	for _, item := range rawRoles {
		m, _ := item.(map[string]interface{})
		statusByRole[fmt.Sprint(m["role"])] = fmt.Sprint(m["status"])
	}
	if statusByRole[RoleCustomer] != "active" || statusByRole[RoleDriver] != "pending" {
		t.Fatalf("expected customer=active and driver=pending in roles, got %+v", statusByRole)
	}

	// Verified merchant in merchants table is auto-activated by AddRole("merchant")
	env.store.mu.Lock()
	env.store.merchants = append(env.store.merchants, maMerchantRow{UserID: cust.ID, Status: "active", IsVerified: true})
	env.store.mu.Unlock()
	mRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/add", map[string]string{"role": RoleMerchant})
	if mRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for verified merchant AddRole, got %d (%s)", mRec.Code, mRec.Body.String())
	}
	_, _, mData := decodeEnvelope(t, mRec)
	if mData["status"] != "approved" {
		t.Fatalf("expected approved status for verified merchant, got %+v", mData)
	}

	// Simulate admin verifying driver in drivers table, then AddRole syncs & activates; duplicate AddRole returns 409
	env.store.mu.Lock()
	env.store.drivers = append(env.store.drivers, maDriverRow{UserID: cust.ID, IsVerified: true})
	env.store.mu.Unlock()

	syncRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/add", map[string]string{"role": "rider"})
	if syncRec.Code != http.StatusOK {
		t.Fatalf("expected 200 syncing verified driver role, got %d (%s)", syncRec.Code, syncRec.Body.String())
	}
	dupRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/add", map[string]string{"role": "driver"})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on already active+approved role, got %d (%s)", dupRec.Code, dupRec.Body.String())
	}

	// Now SwitchRole("rider") succeeds and returns AuthResponse envelope
	swOkRec := env.callAs(cust.ID, cust.Role, http.MethodPost, "/auth/roles/switch", map[string]string{"role": "rider"})
	if swOkRec.Code != http.StatusOK {
		t.Fatalf("expected 200 switching to approved driver via 'rider', got %d (%s)", swOkRec.Code, swOkRec.Body.String())
	}
	ok, _, swData := decodeEnvelope(t, swOkRec)
	userMap, _ := swData["user"].(map[string]interface{})
	if !ok || userMap["role"] != RoleDriver || swData["access_token"] == "" {
		t.Fatalf("unexpected SwitchRole payload: ok=%v data=%+v", ok, swData)
	}
}

func TestMultiAccount_SwitchRolePreservesAdminAndSuperAdmin(t *testing.T) {
	env := newMATestEnv(t, "development")

	for _, adminRole := range []string{RoleAdmin, RoleSuperAdmin} {
		t.Run(adminRole, func(t *testing.T) {
			adm := env.seedUser(t, "Platform "+adminRole, "+88017333333"+map[string]string{RoleAdmin: "01", RoleSuperAdmin: "02"}[adminRole], "pass123", adminRole, StatusActive)
			// Intentionally NO rows in user_active_roles initially!

			// Admin switches to customer
			toCust := env.callAs(adm.ID, adm.Role, http.MethodPost, "/auth/roles/switch", map[string]string{"role": RoleCustomer})
			if toCust.Code != http.StatusOK {
				t.Fatalf("%s -> customer failed (%d): %s", adminRole, toCust.Code, toCust.Body.String())
			}
			_, _, custData := decodeEnvelope(t, toCust)
			custUser := custData["user"].(map[string]interface{})
			if custUser["role"] != RoleCustomer {
				t.Fatalf("expected role=customer after switch, got %v", custUser["role"])
			}

			// Admin switches BACK to admin / super_admin — must NOT be locked out!
			backRec := env.callAs(adm.ID, RoleCustomer, http.MethodPost, "/auth/roles/switch", map[string]string{"role": adminRole})
			if backRec.Code != http.StatusOK {
				t.Fatalf("customer -> %s lockout! got %d (%s)", adminRole, backRec.Code, backRec.Body.String())
			}
			_, _, backData := decodeEnvelope(t, backRec)
			backUser := backData["user"].(map[string]interface{})
			if backUser["role"] != adminRole {
				t.Fatalf("expected role=%s after switching back, got %v", adminRole, backUser["role"])
			}
		})
	}
}

func TestMultiAccount_OTPSendCreateAndLinkValidation(t *testing.T) {
	env := newMATestEnv(t, "development")
	primary := env.seedUser(t, "Primary Owner", "+8801744444441", "pass123", RoleCustomer, StatusActive)
	adminTarget := env.seedUser(t, "Admin User", "+8801744444449", "pass123", RoleAdmin, StatusActive)
	env.seedActiveRole(primary.ID, RoleCustomer, true, true)
	env.seedActiveRole(adminTarget.ID, RoleAdmin, true, true)

	// Invalid phone on send-otp -> 400
	badSend := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/send-otp", map[string]string{
		"phone": "12345", "country_code": "BD",
	})
	if badSend.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid phone send-otp, got %d", badSend.Code)
	}

	// UK local phone normalization on send-otp -> +447873754167 + dev_code in development
	ukSend := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/send-otp", map[string]string{
		"phone": "7873754167", "country_code": "GB",
	})
	if ukSend.Code != http.StatusOK {
		t.Fatalf("expected 200 on UK send-otp, got %d (%s)", ukSend.Code, ukSend.Body.String())
	}
	ok, _, ukData := decodeEnvelope(t, ukSend)
	if !ok || ukData["phone"] != "+447873754167" || ukData["dev_code"] != "123456" {
		t.Fatalf("unexpected send-otp data: ok=%v data=%+v", ok, ukData)
	}

	// Production env must NOT return dev_code
	prodEnv := newMATestEnv(t, "production")
	prodPrimary := prodEnv.seedUser(t, "Prod User", "+8801744444442", "pass123", RoleCustomer, StatusActive)
	prodSend := prodEnv.callAs(prodPrimary.ID, prodPrimary.Role, http.MethodPost, "/auth/accounts/send-otp", map[string]string{
		"phone": "01744444445", "country_code": "BD",
	})
	if prodSend.Code != http.StatusOK {
		t.Fatalf("prod send-otp failed (%d): %s", prodSend.Code, prodSend.Body.String())
	}
	_, _, prodData := decodeEnvelope(t, prodSend)
	if _, leaked := prodData["dev_code"]; leaked {
		t.Fatal("dev_code leaked in production mode!")
	}

	// Self-link via create-otp blocked (400)
	selfRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "01744444441", "otp_code": "123456", "full_name": "Self",
	})
	if selfRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on self create-otp, got %d (%s)", selfRec.Code, selfRec.Body.String())
	}

	// Wrong OTP -> 401
	wrongRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "+447873754167", "country_code": "GB", "otp_code": "000000", "full_name": "UK Sub",
	})
	if wrongRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong OTP, got %d (%s)", wrongRec.Code, wrongRec.Body.String())
	}

	// Valid OTP creates new account + seeds customer role + links + returns session when switch_now=true
	createRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone":        "7873754167",
		"country_code": "GB",
		"otp_code":     "123456",
		"full_name":    "UK Business Account",
		"email":        "ukbiz@kazi.local",
		"password":     "ukpass123",
		"link_type":    "business",
		"label":        "London Shop",
		"switch_now":   true,
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create-otp, got %d (%s)", createRec.Code, createRec.Body.String())
	}
	ok, _, createData := decodeEnvelope(t, createRec)
	if !ok || createData["created"] != true || createData["session"] == nil {
		t.Fatalf("expected created=true and session in create-otp response, got %+v", createData)
	}
	linkedUserMap := createData["linked_user"].(map[string]interface{})
	if linkedUserMap["phone"] != "+447873754167" {
		t.Fatalf("expected normalized +447873754167, got %v", linkedUserMap["phone"])
	}

	// Expired/consumed OTP -> 401 otp_expired
	expRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "+8801744444488", "otp_code": "123456", "full_name": "Expired",
	})
	if expRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on expired OTP, got %d (%s)", expRec.Code, expRec.Body.String())
	}

	// Duplicate email on new account creation -> 409 email_taken
	_, _ = env.svc.SendOTP(context.Background(), "+8801744444487")
	dupEmailRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "+8801744444487", "otp_code": "123456", "full_name": "Dup Email", "email": "ukbiz@kazi.local",
	})
	if dupEmailRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate email in create-otp, got %d (%s)", dupEmailRec.Code, dupEmailRec.Body.String())
	}

	// Existing non-admin account linked via raw-phone OTP key + reactivated after unlink
	existingOther := env.seedUser(t, "Existing Unverified", "+8801744444477", "", RoleCustomer, StatusActive)
	existingOther.PhoneVerified = false
	_ = env.rdb.Set(context.Background(), "otp:01744444477", "654321", 2*time.Minute).Err()
	linkExRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "01744444477", "otp_code": "654321", "label": "Family Phone", "link_type": "family",
	})
	if linkExRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 linking existing account via raw-phone OTP, got %d (%s)", linkExRec.Code, linkExRec.Body.String())
	}
	_, _, linkExData := decodeEnvelope(t, linkExRec)
	if linkExData["created"] != false {
		t.Fatalf("expected created=false for existing user, got %+v", linkExData)
	}
	exAfter, _ := env.repo.FindByID(context.Background(), existingOther.ID)
	if !exAfter.PhoneVerified {
		t.Fatal("expected existing user's phone_verified to be set true after OTP link")
	}
	delEx := env.callAs(primary.ID, primary.Role, http.MethodDelete, "/auth/accounts/"+linkExData["link_id"].(string), nil)
	if delEx.Code != http.StatusOK {
		t.Fatalf("unlink failed: %d", delEx.Code)
	}
	_ = env.rdb.Set(context.Background(), "otp:+8801744444477", "999888", 2*time.Minute).Err()
	reLinkEx := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": "+8801744444477", "otp_code": "999888",
	})
	if reLinkEx.Code != http.StatusOK {
		t.Fatalf("expected 200 reactivating via create-otp, got %d (%s)", reLinkEx.Code, reLinkEx.Body.String())
	}
	_, _, reLinkData := decodeEnvelope(t, reLinkEx)
	if reLinkData["reactivated"] != true {
		t.Fatalf("expected reactivated=true, got %+v", reLinkData)
	}

	// Admin target blocked (403) even with valid OTP
	_, _ = env.svc.SendOTP(context.Background(), adminTarget.Phone)
	admRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/create-otp", map[string]interface{}{
		"phone": adminTarget.Phone, "otp_code": "123456",
	})
	if admRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 linking admin account via create-otp, got %d (%s)", admRec.Code, admRec.Body.String())
	}
}

func TestMultiAccount_LinkListSwitchUnlinkAndReactivation(t *testing.T) {
	env := newMATestEnv(t, "development")
	primary := env.seedUser(t, "Primary User", "+8801755555551", "pass123", RoleCustomer, StatusActive)
	secondary := env.seedUser(t, "Secondary Shop", "+8801755555552", "shop123", RoleMerchant, StatusActive)
	adminUser := env.seedUser(t, "Super Admin", "+8801755555553", "admin123", RoleSuperAdmin, StatusActive)
	disabledUser := env.seedUser(t, "Suspended User", "+8801755555554", "susp123", RoleCustomer, StatusSuspended)
	env.seedActiveRole(primary.ID, RoleCustomer, true, true)
	env.seedActiveRole(secondary.ID, RoleMerchant, true, true)
	env.seedActiveRole(secondary.ID, RoleCustomer, true, true)

	// Wrong password -> 401
	badPass := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": secondary.Phone, "password": "wrong",
	})
	if badPass.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password link, got %d", badPass.Code)
	}

	// Admin target -> 403
	admLink := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": adminUser.Phone, "password": "admin123",
	})
	if admLink.Code != http.StatusForbidden {
		t.Fatalf("expected 403 linking super_admin, got %d (%s)", admLink.Code, admLink.Body.String())
	}

	// Disabled target -> 403
	suspLink := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": disabledUser.Phone, "password": "susp123",
	})
	if suspLink.Code != http.StatusForbidden {
		t.Fatalf("expected 403 linking suspended account, got %d", suspLink.Code)
	}

	// Valid link -> 201
	linkRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": secondary.Phone, "password": "shop123", "label": "My Shop", "link_type": "business",
	})
	if linkRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on LinkAccount, got %d (%s)", linkRec.Code, linkRec.Body.String())
	}
	_, _, linkData := decodeEnvelope(t, linkRec)
	linkID := linkData["id"].(string)

	// Duplicate active link -> 409
	dupRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": secondary.Phone, "password": "shop123",
	})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate active link, got %d", dupRec.Code)
	}

	// ListLinkedAccounts returns standard envelope with available_roles
	listRec := env.callAs(primary.ID, primary.Role, http.MethodGet, "/auth/accounts", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on ListLinkedAccounts, got %d (%s)", listRec.Code, listRec.Body.String())
	}
	var listWrap struct {
		Success bool                `json:"success"`
		Data    []LinkedAccountInfo `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listWrap); err != nil || !listWrap.Success || len(listWrap.Data) != 1 {
		t.Fatalf("unexpected ListLinkedAccounts response: err=%v wrap=%+v", err, listWrap)
	}
	if listWrap.Data[0].UserID != secondary.ID || len(listWrap.Data[0].AvailableRoles) < 2 {
		t.Fatalf("expected secondary user with available_roles, got %+v", listWrap.Data[0])
	}

	// SwitchAccount succeeds (also test target_user_id alias)
	swRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/switch", map[string]string{
		"target_user_id": secondary.ID.String(),
	})
	if swRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on SwitchAccount, got %d (%s)", swRec.Code, swRec.Body.String())
	}
	ok, _, swData := decodeEnvelope(t, swRec)
	if !ok || swData["access_token"] == "" {
		t.Fatalf("expected access_token on SwitchAccount, got %+v", swData)
	}

	// UnlinkAccount deactivates cleanly
	delRec := env.callAs(primary.ID, primary.Role, http.MethodDelete, "/auth/accounts/"+linkID, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on UnlinkAccount, got %d (%s)", delRec.Code, delRec.Body.String())
	}

	// SwitchAccount fails after unlink (403)
	swAfter := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/switch", map[string]string{
		"user_id": secondary.ID.String(),
	})
	if swAfter.Code != http.StatusForbidden {
		t.Fatalf("expected 403 after unlink, got %d", swAfter.Code)
	}

	// Re-linking via OTP reactivates the inactive row instead of failing on UNIQUE(primary_user_id, linked_user_id)
	_, _ = env.svc.SendOTP(context.Background(), secondary.Phone)
	reactRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/link", map[string]string{
		"phone": secondary.Phone, "otp_code": "123456", "label": "Reactivated Shop",
	})
	if reactRec.Code != http.StatusOK {
		t.Fatalf("expected 200 reactivating link via OTP, got %d (%s)", reactRec.Code, reactRec.Body.String())
	}
	ok, _, reactData := decodeEnvelope(t, reactRec)
	if !ok || reactData["reactivated"] != true || reactData["id"] != linkID {
		t.Fatalf("expected reactivated=true with same link id %s, got %+v", linkID, reactData)
	}

	// If secondary user becomes disabled after linking, SwitchAccount must refuse with 403
	env.store.mu.Lock()
	env.store.users[secondary.ID].Status = StatusSuspended
	env.store.mu.Unlock()
	swDisabled := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/switch", map[string]string{
		"user_id": secondary.ID.String(),
	})
	if swDisabled.Code != http.StatusForbidden {
		t.Fatalf("expected 403 switching to suspended linked user, got %d (%s)", swDisabled.Code, swDisabled.Body.String())
	}
}

func TestMultiAccount_RegisterSubAccountIsolation(t *testing.T) {
	env := newMATestEnv(t, "development")
	primary := env.seedUser(t, "Primary Customer", "+8801766666661", "primpass", RoleCustomer, StatusActive)
	env.seedActiveRole(primary.ID, RoleCustomer, true, true)

	// Same phone -> 400 same_phone
	sameRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/register-sub", map[string]string{
		"full_name": "Same Phone", "phone": "01766666661", "password": "password123",
	})
	if sameRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 same_phone, got %d (%s)", sameRec.Code, sameRec.Body.String())
	}
	_, _, sameData := decodeEnvelope(t, sameRec)
	if errMap, _ := sameData["_error"].(map[string]interface{}); errMap["code"] != "same_phone" {
		t.Fatalf("expected code=same_phone, got %+v", sameData)
	}

	// New phone -> creates isolated Customer account + linked_accounts row + returns AuthResponse without altering primary user
	subRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/register-sub", map[string]string{
		"full_name":    "Rider Fleet Sub",
		"phone":        "01766666662",
		"country_code": "BD",
		"password":     "subpass123",
		"label":        "Rider Account",
		"link_type":    "business",
	})
	if subRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register-sub, got %d (%s)", subRec.Code, subRec.Body.String())
	}
	ok, _, subData := decodeEnvelope(t, subRec)
	if !ok || subData["access_token"] == "" {
		t.Fatalf("expected AuthResponse with access_token, got %+v", subData)
	}
	subUser := subData["user"].(map[string]interface{})
	if subUser["id"] == primary.ID.String() || subUser["phone"] != "+8801766666662" || subUser["role"] != RoleCustomer {
		t.Fatalf("unexpected sub user returned: %+v", subUser)
	}

	// Primary user remained completely untouched
	primAfter, _ := env.repo.FindByID(context.Background(), primary.ID)
	if primAfter.Phone != "+8801766666661" || primAfter.FullName != "Primary Customer" || primAfter.Role != RoleCustomer {
		t.Fatalf("primary user was mutated by register-sub: %+v", primAfter)
	}

	// Existing phone with wrong password -> 401 invalid_credentials
	wrongRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/register-sub", map[string]string{
		"full_name": "Rider Fleet Sub", "phone": "+8801766666662", "password": "wrongpassword",
	})
	if wrongRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password for existing phone, got %d (%s)", wrongRec.Code, wrongRec.Body.String())
	}

	// Existing phone with matching password (from another primary user) -> links + returns AuthResponse
	otherPrimary := env.seedUser(t, "Other Primary", "+8801766666663", "otherpass", RoleCustomer, StatusActive)
	matchRec := env.callAs(otherPrimary.ID, otherPrimary.Role, http.MethodPost, "/auth/accounts/register-sub", map[string]string{
		"full_name": "Rider Fleet Sub", "phone": "+8801766666662", "password": "subpass123",
	})
	if matchRec.Code != http.StatusOK {
		t.Fatalf("expected 200 linking existing phone with matching password, got %d (%s)", matchRec.Code, matchRec.Body.String())
	}
	_, _, matchData := decodeEnvelope(t, matchRec)
	matchUser := matchData["user"].(map[string]interface{})
	if matchUser["id"] != subUser["id"] {
		t.Fatalf("expected existing sub user id %v, got %v", subUser["id"], matchUser["id"])
	}

	// Existing admin account cannot be claimed via register-sub -> 403
	adm := env.seedUser(t, "Admin Protected", "+8801766666669", "admpass123", RoleAdmin, StatusActive)
	admSubRec := env.callAs(primary.ID, primary.Role, http.MethodPost, "/auth/accounts/register-sub", map[string]string{
		"full_name": "Admin", "phone": adm.Phone, "password": "admpass123",
	})
	if admSubRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 claiming admin via register-sub, got %d (%s)", admSubRec.Code, admSubRec.Body.String())
	}
}
