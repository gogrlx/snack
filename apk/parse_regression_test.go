package apk

import (
	"reflect"
	"testing"

	"github.com/gogrlx/snack"
)

func TestParseListInstalledRecords(t *testing.T) {
	output := "\n  lib-ssl-dev-3.2.1-r2 x86_64 {openssl} (Apache-2.0) [installed]\r\n\npython3-3.12.8-r0 aarch64 {python3} (PSF-2.0) [installed]\n"
	want := []snack.Package{
		{Name: "lib-ssl-dev", Version: "3.2.1-r2", Arch: "x86_64", Installed: true},
		{Name: "python3", Version: "3.12.8-r0", Arch: "aarch64", Installed: true},
	}
	if got := parseListInstalled(output); !reflect.DeepEqual(got, want) {
		t.Fatalf("parseListInstalled() = %#v, want %#v", got, want)
	}
}

func TestParseSearchMixedFormats(t *testing.T) {
	output := "\n lib-ssl-dev-3.2.1-r2 - TLS library - development files\r\n\nbusybox-1.37.0-r1\n"
	want := []snack.Package{
		{Name: "lib-ssl-dev", Version: "3.2.1-r2", Description: "TLS library - development files"},
		{Name: "busybox", Version: "1.37.0-r1"},
	}
	if got := parseSearch(output); !reflect.DeepEqual(got, want) {
		t.Fatalf("parseSearch() = %#v, want %#v", got, want)
	}
}

func TestParseUpgradeSimulationRecords(t *testing.T) {
	output := "fetch https://example.invalid/APKINDEX.tar.gz\n(1/3) Upgrading lib-ssl-dev (3.2.0-r0 -> 3.2.1-r2)\r\n(2/3) Installing new-package (1.0-r0)\n(3/3) Upgrading busybox (1.36.0-r0 -> 1.37.0-r1)\nOK: 50 MiB in 30 packages\n"
	want := []snack.Package{
		{Name: "lib-ssl-dev", Version: "3.2.1-r2", Installed: true},
		{Name: "busybox", Version: "1.37.0-r1", Installed: true},
	}
	if got := parseUpgradeSimulation(output); !reflect.DeepEqual(got, want) {
		t.Fatalf("parseUpgradeSimulation() = %#v, want %#v", got, want)
	}
}

func TestParseEmptyPackageOutput(t *testing.T) {
	parsers := map[string]func(string) []snack.Package{
		"list":    parseListInstalled,
		"search":  parseSearch,
		"upgrade": parseUpgradeSimulation,
	}
	for name, parse := range parsers {
		t.Run(name, func(t *testing.T) {
			if got := parse(" \r\n\t\n"); len(got) != 0 {
				t.Fatalf("whitespace output produced packages: %#v", got)
			}
		})
	}
}
