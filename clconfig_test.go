package clconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadConfigLoadsMetricLifetimeDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	body := `{"database_data":[{"host":"h","metrics_raw_days":7,"metrics_1h_days":90}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c := New(CLOKI_READER, []string{path}, "", "")
	c.ReadConfig()

	if len(c.Setting.DATABASE_DATA) != 1 {
		t.Fatalf("got %d databases, want 1", len(c.Setting.DATABASE_DATA))
	}
	db := c.Setting.DATABASE_DATA[0]
	if db.MetricsRawDays != 7 || db.MetricsHourDays != 90 {
		t.Fatalf("got raw=%d hour=%d, want raw=7 hour=90", db.MetricsRawDays, db.MetricsHourDays)
	}
}
