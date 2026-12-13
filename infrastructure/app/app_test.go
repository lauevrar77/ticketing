package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"osl.ifapme.be/infrastructure/config"
	"osl.ifapme.be/infrastructure/database"
	"osl.ifapme.be/infrastructure/database/sqlite"
	"osl.ifapme.be/infrastructure/security"
	"osl.ifapme.be/models"
)

var errSentinel = errors.New("boom")

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func sqliteConfig(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{
		Server: config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
			SQLite: config.SQLiteConfig{Path: filepath.Join(t.TempDir(), "test.db")},
		},
	}
}

func openTestDB(t *testing.T, cfg *config.Config) *sql.DB {
	t.Helper()
	db, err := sqlite.Open(cfg.Database.SQLite.Path)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func webFS() fs.FS {
	return os.DirFS("../../web")
}

func TestOpenDatabaseSQLite(t *testing.T) {
	cfg := sqliteConfig(t)

	db, queries, err := openDatabase(cfg)
	if err != nil {
		t.Fatalf("openDatabase returned error: %v", err)
	}
	defer db.Close()

	if _, ok := queries.(sqlite.Queries); !ok {
		t.Errorf("queries = %T, want sqlite.Queries", queries)
	}
}

func TestOpenDatabasePostgres(t *testing.T) {
	cfg := &config.Config{Database: config.DatabaseConfig{
		Driver:   "postgres",
		Postgres: config.PostgresConfig{DSN: "postgres://localhost/db?sslmode=disable"},
	}}

	db, queries, err := openDatabase(cfg)
	if err != nil {
		t.Fatalf("openDatabase returned error: %v", err)
	}
	defer db.Close()

	if queries == nil {
		t.Fatal("queries is nil")
	}
}

func TestOpenDatabaseUnsupportedDriver(t *testing.T) {
	cfg := &config.Config{Database: config.DatabaseConfig{Driver: "mysql"}}

	_, _, err := openDatabase(cfg)
	if err == nil {
		t.Fatal("openDatabase with unsupported driver should fail")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Errorf("error = %v, want unsupported driver error", err)
	}
}

func TestBuildRouterSuccess(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	store := database.New(db, sqlite.Queries{})

	router, err := buildRouter(store, security.NewHasher(), cfg, webFS(), testLogger())
	if err != nil {
		t.Fatalf("buildRouter returned error: %v", err)
	}
	if router == nil {
		t.Fatal("router is nil")
	}
}

func TestBuildRouterInvalidTemplates(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	store := database.New(db, sqlite.Queries{})

	fsys := fstest.MapFS{
		"templates/partials.html":      &fstest.MapFile{Data: []byte(`{{ define "p" }}{{ .Broken `)},
		"templates/ticket/new.html":    &fstest.MapFile{Data: []byte(`{{ define "x" }}x{{ end }}`)},
		"templates/auth/login.html":    &fstest.MapFile{Data: []byte(`{{ define "y" }}y{{ end }}`)},
		"templates/operator/list.html": &fstest.MapFile{Data: []byte(`{{ define "z" }}z{{ end }}`)},
		"templates/account/form.html":  &fstest.MapFile{Data: []byte(`{{ define "w" }}w{{ end }}`)},
	}

	_, err := buildRouter(store, security.NewHasher(), cfg, fsys, testLogger())
	if err == nil {
		t.Fatal("buildRouter should fail with invalid templates")
	}
	if !strings.Contains(err.Error(), "build view") {
		t.Errorf("error = %v, want build view error", err)
	}
}

func TestNewServer(t *testing.T) {
	handler := http.NewServeMux()

	server := newServer("127.0.0.1:8081", handler)

	if server.Addr != "127.0.0.1:8081" {
		t.Errorf("Addr = %q, want 127.0.0.1:8081", server.Addr)
	}
	if server.Handler != handler {
		t.Error("Handler should be the provided handler")
	}
	if server.ReadHeaderTimeout != 10*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want %v", server.ReadHeaderTimeout, 10*time.Second)
	}
}

func TestServeReturnsNilWhenServerClosed(t *testing.T) {
	server := &http.Server{}
	_ = server.Close()

	if err := serve(server); err != nil {
		t.Errorf("serve returned error: %v, want nil", err)
	}
}

func TestServeReturnsListenError(t *testing.T) {
	server := &http.Server{Addr: "localhost"} // port manquant -> erreur net.Listen

	err := serve(server)
	if err == nil {
		t.Fatal("serve should fail with an invalid address")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}

func TestRunSuccessPathThenServeError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	err := run(cfg, db, sqlite.Queries{}, testLogger(), webFS())
	if err == nil {
		t.Fatal("run should fail because the server address is invalid")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}

func TestRunMigrateError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	_ = db.Close()

	err := run(cfg, db, sqlite.Queries{}, testLogger(), webFS())
	if err == nil {
		t.Fatal("run should fail when migrations cannot be applied")
	}
	if !strings.Contains(err.Error(), "apply migration") {
		t.Errorf("error = %v, want migration error", err)
	}
}

func TestRunBuildRouterError(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)

	fsys := fstest.MapFS{
		"templates/partials.html":      &fstest.MapFile{Data: []byte(`{{ define "p" }}{{ .Broken `)},
		"templates/ticket/new.html":    &fstest.MapFile{Data: []byte(`{{ define "x" }}x{{ end }}`)},
		"templates/auth/login.html":    &fstest.MapFile{Data: []byte(`{{ define "y" }}y{{ end }}`)},
		"templates/operator/list.html": &fstest.MapFile{Data: []byte(`{{ define "z" }}z{{ end }}`)},
		"templates/account/form.html":  &fstest.MapFile{Data: []byte(`{{ define "w" }}w{{ end }}`)},
	}

	err := run(cfg, db, sqlite.Queries{}, testLogger(), fsys)
	if err == nil {
		t.Fatal("run should fail with invalid templates")
	}
	if !strings.Contains(err.Error(), "build view") {
		t.Errorf("error = %v, want build view error", err)
	}
}

func TestRunOpenDatabaseError(t *testing.T) {
	cfg := &config.Config{
		Server:   config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{Driver: "mysql"},
	}

	err := Run(cfg, testLogger())
	if err == nil {
		t.Fatal("Run should fail when the driver is unsupported")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Errorf("error = %v, want unsupported driver error", err)
	}
}

func TestRunEndToEndWithInvalidAddress(t *testing.T) {
	t.Chdir("../..") // rend le répertoire web accessible

	cfg := &config.Config{
		Server: config.ServerConfig{Addr: "localhost"},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
			SQLite: config.SQLiteConfig{Path: filepath.Join(t.TempDir(), "run.db")},
		},
	}

	err := Run(cfg, testLogger())
	if err == nil {
		t.Fatal("Run should fail to serve on an invalid address")
	}
	if !strings.Contains(err.Error(), "serve") {
		t.Errorf("error = %v, want serve error", err)
	}
}

func TestNewRouterRegistersRoutes(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	if err := database.Migrate(context.Background(), db, sqlite.Queries{}); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	store := database.New(db, sqlite.Queries{})

	router, err := buildRouter(store, security.NewHasher(), cfg, webFS(), testLogger())
	if err != nil {
		t.Fatalf("buildRouter returned error: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/login", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("GET /login status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestNewRouterPublicCommentRoute(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	if err := database.Migrate(context.Background(), db, sqlite.Queries{}); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	store := database.New(db, sqlite.Queries{})

	router, err := buildRouter(store, security.NewHasher(), cfg, webFS(), testLogger())
	if err != nil {
		t.Fatalf("buildRouter returned error: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/tickets/missing/comments", strings.NewReader("author=Anon&comment=hello"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("POST /tickets/missing/comments status = %d, want %d (no session redirect)", recorder.Code, http.StatusNotFound)
	}
}

type fakeHasher struct {
	hash  string
	err   error
	got   string
	calls int
}

func (h *fakeHasher) Hash(plain string) (string, error) {
	h.calls++
	h.got = plain
	return h.hash, h.err
}

type fakeSeeder struct {
	count     int
	countErr  error
	created   *models.Operator
	createErr error
}

func (s *fakeSeeder) CountOperators(context.Context) (int, error) {
	return s.count, s.countErr
}

func (s *fakeSeeder) CreateOperator(_ context.Context, o *models.Operator) error {
	s.created = o
	return s.createErr
}

func TestSeedOperatorCreatesWhenEmpty(t *testing.T) {
	cfg := sqliteConfig(t)
	db := openTestDB(t, cfg)
	ctx := context.Background()
	if err := database.Migrate(ctx, db, sqlite.Queries{}); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	store := database.New(db, sqlite.Queries{})
	hasher := &fakeHasher{hash: "hashed"}
	seed := config.SeedConfig{
		Email:     "seed@example.org",
		Password:  "secret",
		FirstName: "Ada",
		LastName:  "Lovelace",
	}

	if err := seedOperator(ctx, store, hasher, seed, testLogger()); err != nil {
		t.Fatalf("seedOperator returned error: %v", err)
	}

	if hasher.got != "secret" {
		t.Errorf("hashed password = %q, want secret", hasher.got)
	}

	count, err := store.CountOperators(ctx)
	if err != nil {
		t.Fatalf("CountOperators returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("operator count = %d, want 1", count)
	}

	operator, err := store.GetOperatorByEmail(ctx, seed.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}
	if operator.PasswordHash != "hashed" {
		t.Errorf("PasswordHash = %q, want hashed", operator.PasswordHash)
	}
	if operator.FirstName != "Ada" || operator.LastName != "Lovelace" {
		t.Errorf("names = %q %q, want Ada Lovelace", operator.FirstName, operator.LastName)
	}
}

func TestSeedOperatorSkipsWhenOperatorsExist(t *testing.T) {
	seeder := &fakeSeeder{count: 1}
	hasher := &fakeHasher{hash: "hashed"}

	err := seedOperator(context.Background(), seeder, hasher, config.SeedConfig{Email: "a@b.c", Password: "x"}, testLogger())
	if err != nil {
		t.Fatalf("seedOperator returned error: %v", err)
	}
	if seeder.created != nil {
		t.Error("no operator should be created when one already exists")
	}
	if hasher.calls != 0 {
		t.Error("password should not be hashed when seeding is skipped")
	}
}

func TestSeedOperatorSkipsWithoutEmail(t *testing.T) {
	seeder := &fakeSeeder{}
	hasher := &fakeHasher{hash: "hashed"}

	err := seedOperator(context.Background(), seeder, hasher, config.SeedConfig{}, testLogger())
	if err != nil {
		t.Fatalf("seedOperator returned error: %v", err)
	}
	if seeder.created != nil {
		t.Error("no operator should be created without a seed email")
	}
	if hasher.calls != 0 {
		t.Error("password should not be hashed without a seed email")
	}
}

func TestSeedOperatorCountError(t *testing.T) {
	seeder := &fakeSeeder{countErr: errSentinel}

	err := seedOperator(context.Background(), seeder, &fakeHasher{}, config.SeedConfig{Email: "a@b.c", Password: "x"}, testLogger())
	if err == nil || !strings.Contains(err.Error(), "count operators") {
		t.Errorf("error = %v, want count operators error", err)
	}
}

func TestSeedOperatorHashError(t *testing.T) {
	seeder := &fakeSeeder{}
	hasher := &fakeHasher{err: errSentinel}

	err := seedOperator(context.Background(), seeder, hasher, config.SeedConfig{Email: "a@b.c", Password: "x"}, testLogger())
	if err == nil || !strings.Contains(err.Error(), "hash seed password") {
		t.Errorf("error = %v, want hash seed password error", err)
	}
	if seeder.created != nil {
		t.Error("no operator should be created when hashing fails")
	}
}

func TestSeedOperatorCreateError(t *testing.T) {
	seeder := &fakeSeeder{createErr: errSentinel}
	hasher := &fakeHasher{hash: "hashed"}

	err := seedOperator(context.Background(), seeder, hasher, config.SeedConfig{Email: "a@b.c", Password: "x"}, testLogger())
	if err == nil || !strings.Contains(err.Error(), "create seed operator") {
		t.Errorf("error = %v, want create seed operator error", err)
	}
}

func TestRunSeedOperatorError(t *testing.T) {
	cfg := sqliteConfig(t)
	cfg.Auth = config.AuthConfig{
		SessionTTL: "24h",
		Seed:       config.SeedConfig{Email: "seed@example.org", Password: "secret"},
	}
	db := openTestDB(t, cfg)

	// Table `operators` incompatible avec le schéma attendu : la migration la
	// laisse telle quelle, mais l'insertion de l'opérateur initial échoue.
	if _, err := db.ExecContext(context.Background(), "CREATE TABLE operators (bogus TEXT)"); err != nil {
		t.Fatalf("create bogus operators table: %v", err)
	}

	err := run(cfg, db, sqlite.Queries{}, testLogger(), webFS())
	if err == nil || !strings.Contains(err.Error(), "create seed operator") {
		t.Errorf("error = %v, want create seed operator error", err)
	}
}

func TestOpenDatabaseSQLiteError(t *testing.T) {
	original := openSQLite
	t.Cleanup(func() { openSQLite = original })
	openSQLite = func(string) (*sql.DB, error) { return nil, errSentinel }

	cfg := sqliteConfig(t)

	_, _, err := openDatabase(cfg)
	if err == nil || !errors.Is(err, errSentinel) {
		t.Errorf("error = %v, want %v", err, errSentinel)
	}
}

func TestOpenDatabasePostgresError(t *testing.T) {
	original := openPostgres
	t.Cleanup(func() { openPostgres = original })
	openPostgres = func(string) (*sql.DB, error) { return nil, errSentinel }

	cfg := &config.Config{Database: config.DatabaseConfig{
		Driver:   "postgres",
		Postgres: config.PostgresConfig{DSN: "postgres://localhost/db"},
	}}

	_, _, err := openDatabase(cfg)
	if err == nil || !errors.Is(err, errSentinel) {
		t.Errorf("error = %v, want %v", err, errSentinel)
	}
}
