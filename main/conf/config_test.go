package conf

import (
	"os"
	"path/filepath"
	"testing"
)

func writeState(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "keepalive.state")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestResolveHA(t *testing.T) {
	// 测试机上不应有 HA 标记脚本，指向不存在的路径保证可重复。
	old := haMasterScript
	haMasterScript = filepath.Join(t.TempDir(), "to_master.sh")
	defer func() { haMasterScript = old }()

	// MASTER：覆盖配置的 active=false，成为主。
	c := &Config{Active: false, HAStateFile: writeState(t, "MASTER\n")}
	c.ResolveHA()
	if !c.Active {
		t.Fatal("MASTER should be active")
	}

	// BACKUP：覆盖配置的 active=true，成为备，不取 token。
	c = &Config{Active: true, HAStateFile: writeState(t, "BACKUP\n")}
	c.ResolveHA()
	if c.Active {
		t.Fatal("BACKUP should be standby")
	}

	// 状态文件不存在且非 HA 部署：按配置走。
	c = &Config{Active: true, HAStateFile: filepath.Join(t.TempDir(), "nope.state")}
	c.ResolveHA()
	if !c.Active {
		t.Fatal("missing state file on non-HA should keep config active")
	}

	// haStateFile=none：关闭自动判断，按配置走。
	c = &Config{Active: false, HAStateFile: "none"}
	c.ResolveHA()
	if c.Active {
		t.Fatal("none should keep config active")
	}
}
