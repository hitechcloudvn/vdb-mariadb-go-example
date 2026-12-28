package notes_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hitechcloudvn/vdb-mariadb-go-example/internal/config"
	"github.com/hitechcloudvn/vdb-mariadb-go-example/internal/database"
	"github.com/hitechcloudvn/vdb-mariadb-go-example/internal/notes"
)

// These tests need a MariaDB server (CI: TLS-only 10.11, 11.4 and 11.8) and VDB_* variables.
func setup(t *testing.T) (*httptest.Server, notes.Store) {
	t.Helper()
	if os.Getenv("VDB_HOST") == "" {
		t.Skip("VDB_HOST not set; skipping integration test")
	}
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	db, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM notes"); err != nil {
		t.Fatal(err)
	}
	store := notes.Store{DB: db, Timeout: 5 * time.Second}
	srv := httptest.NewServer(notes.Handler(store, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)
	return srv, store
}

func do(t *testing.T, method, url, body string, out any) int {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

func TestMigrateIsIdempotent(t *testing.T) {
	_, store := setup(t)
	applied, err := database.Migrate(context.Background(), store.DB)
	if err != nil || len(applied) != 0 {
		t.Fatalf("second run applied %v, err %v", applied, err)
	}
	var collation string
	err = store.DB.QueryRow(`SELECT TABLE_COLLATION FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notes'`).Scan(&collation)
	if err != nil || collation != "utf8mb4_uca1400_vietnamese_ai_ci" {
		t.Fatalf("collation %q, err %v", collation, err)
	}
}

func TestHealthOverTLS(t *testing.T) {
	srv, _ := setup(t)
	var body map[string]any
	if code := do(t, "GET", srv.URL+"/health", "", &body); code != http.StatusOK {
		t.Fatalf("status %d: %v", code, body)
	}
	if !strings.Contains(body["version"].(string), "MariaDB") {
		t.Errorf("version %v", body["version"])
	}
	if os.Getenv("VDB_SSL_CA") != "" && !strings.HasPrefix(body["tls"].(string), "TLSv1.") {
		t.Errorf("expected a TLS connection, got %v", body["tls"])
	}
}

func TestCreateValidateAndToggle(t *testing.T) {
	srv, _ := setup(t)
	title := "Đặt vé tàu Hà Nội – Đà Nẵng: ă â đ ê ô ơ ư 🍜"
	var note notes.Note
	payload, _ := json.Marshal(map[string]string{"title": "  " + title + " "})
	if code := do(t, "POST", srv.URL+"/notes", string(payload), &note); code != http.StatusCreated {
		t.Fatalf("create: %d", code)
	}
	if note.Title != title || note.Done || note.CreatedAt.IsZero() {
		t.Fatalf("stored %+v", note)
	}

	if code := do(t, "POST", srv.URL+"/notes", `{"title": ""}`, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("empty title: %d", code)
	}
	if code := do(t, "POST", srv.URL+"/notes", `{`, nil); code != http.StatusBadRequest {
		t.Errorf("bad JSON: %d", code)
	}

	var toggled notes.Note
	if code := do(t, "PATCH", srv.URL+"/notes/"+strconv.FormatInt(note.ID, 10), `{"done": true}`, &toggled); code != http.StatusOK || !toggled.Done {
		t.Fatalf("toggle: %d %+v", code, toggled)
	}
	if code := do(t, "PATCH", srv.URL+"/notes/999999999", `{"done": true}`, nil); code != http.StatusNotFound {
		t.Errorf("missing note: %d", code)
	}
}

func TestVietnameseSearchAndSort(t *testing.T) {
	srv, store := setup(t)
	ctx := context.Background()
	for _, n := range [][2]string{
		{"Mua cà phê sữa đá", "Ghé quán đầu ngõ, mua hai ly mang về văn phòng."},
		{"Đặt vé tàu Hà Nội – Đà Nẵng", "Chọn giường nằm khoang bốn."},
		{"Gọi điện cho bà Nguyễn Thị Hằng", "Hỏi lịch khám mắt."},
		{"Nấu phở bò cuối tuần", "Mua xương ống, quế, hồi và bánh phở tươi."},
	} {
		body := n[1]
		if _, err := store.Create(ctx, n[0], &body); err != nil {
			t.Fatal(err)
		}
	}
	first := func(q string) string {
		var list []notes.Note
		do(t, "GET", srv.URL+"/notes?q="+url.QueryEscape(q), "", &list)
		if len(list) == 0 {
			return ""
		}
		return list[0].Title
	}
	cases := map[string]string{
		"ha nôi":          "Đặt vé tàu Hà Nội – Đà Nẵng",     // tone marks ignored
		"NGUYÊN THI HĂNG": "Gọi điện cho bà Nguyễn Thị Hằng", // tone marks and case ignored
		"ca phê":          "Mua cà phê sữa đá",               // needs innodb_ft_min_token_size=2
		"pho":             "",                                // ơ is a separate letter
		"phở":             "Nấu phở bò cuối tuần",
	}
	for q, want := range cases {
		if got := first(q); got != want {
			t.Errorf("search %q: got %q, want %q", q, got, want)
		}
	}

	if _, err := store.DB.Exec("DELETE FROM notes"); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Đào", "Dũng", "An", "Ân", "Ăn", "Bình"} {
		if _, err := store.Create(ctx, title, nil); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := store.DB.Query("SELECT title FROM notes ORDER BY title")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	if want := []string{"An", "Ăn", "Ân", "Bình", "Dũng", "Đào"}; !slices.Equal(got, want) {
		t.Errorf("sort order %v, want %v", got, want)
	}
}

func TestQueryTimeout(t *testing.T) {
	_, store := setup(t)
	store.Timeout = 200 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), store.Timeout)
	defer cancel()
	start := time.Now()
	_, err := store.DB.ExecContext(ctx, "SELECT SLEEP(5)")
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("context timeout not enforced: err=%v after %s", err, time.Since(start))
	}
}
