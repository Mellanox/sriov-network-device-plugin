// SPDX-FileCopyrightText: Copyright (c) 2023-2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const issueConfig = `{
  "resourceList": [
    {
      "resourceName": "asap2_mport_vf",
      "resourcePrefix": "nvidia.com",
      "selectors": {
        "devices": ["101e"],
        "pfNames": ["enP6p3s0np0#6-13", "enP22p3s0np0#6-13"],
        "vendors": ["15b3"]
      }
    }
  ]
}`

func TestSelectorsHaveLocalPF(t *testing.T) {
	netDir := t.TempDir() // empty: no PF interfaces present on this node

	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(issueConfig), &jsonData); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	resourceList := jsonData["resourceList"].([]interface{})
	resource := resourceList[0].(map[string]interface{})

	// No PF with base name "enP6p3s0np0" or "enP22p3s0np0" exists on this test host,
	// so the resource's PFs should be reported as absent.
	if selectorsHaveLocalPF(resource["selectors"], netDir) {
		t.Errorf("expected no PF present on this host, got true")
	}
}

func TestSelectorsHaveLocalPF_NoPFNamesSelector(t *testing.T) {
	resource := map[string]interface{}{
		"resourceName": "some_accel",
		"selectors": map[string]interface{}{
			"vendors": []interface{}{"15b3"},
		},
	}
	if !selectorsHaveLocalPF(resource["selectors"], t.TempDir()) {
		t.Errorf("expected true when no pfNames selector is configured")
	}
}

func TestSelectorsHaveLocalPF_StripsVFRangeSuffix(t *testing.T) {
	dir := t.TempDir()
	createSriovPF(t, dir, "enP6p3s0np0")
	resource := map[string]interface{}{
		"selectors": map[string]interface{}{
			"pfNames": []interface{}{"enP6p3s0np0#6-13"},
		},
	}
	if !selectorsHaveLocalPF(resource["selectors"], dir) {
		t.Errorf("expected true when base PF name exists on host, VF-range suffix stripped")
	}
}

func TestSelectorsHaveLocalPF_SelectorListWithNoPresentPF(t *testing.T) {
	netDir := t.TempDir()

	resource := map[string]interface{}{
		"selectors": []interface{}{
			map[string]interface{}{"pfNames": []interface{}{"enP6p3s0np0#6-13"}},
			map[string]interface{}{"pfNames": []interface{}{"enP22p3s0np0#6-13"}},
		},
	}
	if selectorsHaveLocalPF(resource["selectors"], netDir) {
		t.Error("expected no PF present when every selector's PF is absent")
	}
}

func TestSelectorsHaveLocalPF_SelectorListWithPresentPF(t *testing.T) {
	dir := t.TempDir()
	createSriovPF(t, dir, "enP22p3s0np0")
	resource := map[string]interface{}{
		"selectors": []interface{}{
			map[string]interface{}{"pfNames": []interface{}{"enP6p3s0np0#6-13"}},
			map[string]interface{}{"pfNames": []interface{}{"enP22p3s0np0#6-13"}},
		},
	}
	if !selectorsHaveLocalPF(resource["selectors"], dir) {
		t.Error("expected a present PF in one selector to make the resource applicable")
	}
}

func TestSelectorsHaveLocalPF_MatchesPFNameCaseInsensitively(t *testing.T) {
	dir := t.TempDir()
	createSriovPF(t, dir, "enp6p3s0np0")
	resource := map[string]interface{}{
		"selectors": map[string]interface{}{
			"pfNames": []interface{}{"enP6p3s0np0#6-13"},
		},
	}
	if !selectorsHaveLocalPF(resource["selectors"], dir) {
		t.Error("expected PF matching to use the device plugin's case-insensitive semantics")
	}
}

func TestSelectorsHaveLocalPF_RequiresSriovPF(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "enP6p3s0np0"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	resource := map[string]interface{}{
		"selectors": map[string]interface{}{
			"pfNames": []interface{}{"enP6p3s0np0#6-13"},
		},
	}
	if selectorsHaveLocalPF(resource["selectors"], dir) {
		t.Error("expected false when matching interface is not an SR-IOV PF")
	}
}

func TestSocketPrefix(t *testing.T) {
	tests := []struct {
		name, resourcePrefix, want string
	}{
		{"no resourcePrefix uses the sriovdp prefix", "", defaultResourcePrefix},
		{"resourcePrefix overrides the sriovdp prefix", "nvidia.com", "nvidia.com"},
	}
	for _, tt := range tests {
		if got := socketPrefix(tt.resourcePrefix, defaultResourcePrefix); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestSocketPrefix_ConfigWithoutResourcePrefix(t *testing.T) {
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(`{"resourceList": [{"resourceName": "a"}, {"resourceName": "b", "resourcePrefix": ""}]}`),
		&jsonData); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, r := range jsonData["resourceList"].([]interface{}) {
		resource := r.(map[string]interface{})
		resourcePrefix, _ := resource["resourcePrefix"].(string)
		if got := socketPrefix(resourcePrefix, defaultResourcePrefix); got != "intel.com" {
			t.Errorf("resource %v: got prefix %q, want %q", resource["resourceName"], got, "intel.com")
		}
	}
}

func TestSocketDir(t *testing.T) {
	registryDir := filepath.Join(t.TempDir(), "plugins_registry")
	deprecatedDir := filepath.Join(t.TempDir(), "device-plugins")

	if got := socketDir(registryDir, deprecatedDir); got != deprecatedDir {
		t.Errorf("registry dir absent: got %q, want %q", got, deprecatedDir)
	}
	if err := os.Mkdir(registryDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if got := socketDir(registryDir, deprecatedDir); got != registryDir {
		t.Errorf("registry dir present: got %q, want %q", got, registryDir)
	}
}

var vfioSelector = map[string]interface{}{
	"vendors": []interface{}{"15b3"},
	"devices": []interface{}{"101e"},
	"drivers": []interface{}{"vfio-pci"},
}

func TestSelectorsHaveLocalDevice(t *testing.T) {
	dir := t.TempDir()
	createPCIDevice(t, dir, "0000:3b:00.0", "8086", "1572", "i40e")
	createPCIDevice(t, dir, "0000:c5:00.2", "15b3", "101e", "mlx5_core")
	createPCIDevice(t, dir, "0000:c5:00.3", "15b3", "1018", "")

	intel := map[string]interface{}{"vendors": []interface{}{"8086"}, "devices": []interface{}{"154c"}}
	tests := []struct {
		name      string
		selectors interface{}
		pciDir    string
		want      bool
	}{
		{"no matching device", intel, dir, false},
		{"matching IDs on another driver", vfioSelector, dir, false},
		{"matching vendor and driver", map[string]interface{}{
			"vendors": []interface{}{"15b3"}, "drivers": []interface{}{"mlx5_core"}}, dir, true},
		{"matching device without a driver", map[string]interface{}{"devices": []interface{}{"1018"}}, dir, false},
		{"no vendors, devices or drivers", map[string]interface{}{"pciAddresses": []interface{}{"0000:00:00.0"}}, dir, true},
		{"non-string entry", map[string]interface{}{"vendors": []interface{}{5.0}}, dir, true},
		{"unreadable PCI dir", intel, filepath.Join(dir, "missing"), true},
		{"selector list without a match", []interface{}{intel, vfioSelector}, dir, false},
		{"selector list with a match", []interface{}{intel, map[string]interface{}{"devices": []interface{}{"101e"}}}, dir, true},
	}
	for _, tt := range tests {
		if got := selectorsHaveLocalDevice(tt.selectors, tt.pciDir); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestSelectorsHaveLocalDevice_VFsCreatedLater(t *testing.T) {
	dir := t.TempDir()
	createPCIDevice(t, dir, "0000:c5:00.0", "15b3", "a2d6", "mlx5_core") // the PF, before VFs exist
	if selectorsHaveLocalDevice(vfioSelector, dir) {
		t.Fatal("expected the resource to be skipped before its VFs exist")
	}
	// The next probe checks the resource again, so the missing socket fails
	// the probe and the plugin restarts to serve the new VF.
	createPCIDevice(t, dir, "0000:c5:00.2", "15b3", "101e", "vfio-pci")
	if !selectorsHaveLocalDevice(vfioSelector, dir) {
		t.Error("expected the resource to be checked once a matching VF exists")
	}
}

func TestSkipReason(t *testing.T) {
	netDir, pciDir := t.TempDir(), t.TempDir()
	createSriovPF(t, netDir, "p0")
	createPCIDevice(t, pciDir, "0000:c5:00.2", "15b3", "101e", "vfio-pci")

	tests := []struct {
		name      string
		selectors interface{}
		want      string
	}{
		{"no selectors", nil, ""},
		{"PF absent", map[string]interface{}{"pfNames": []interface{}{"p1"}},
			"none of its configured PFs are present on this node."},
		{"PF present, no matching device", map[string]interface{}{
			"pfNames": []interface{}{"p0"}, "devices": []interface{}{"1018"}},
			"no device on this node matches its vendors, devices and drivers."},
		{"PF and device present", map[string]interface{}{
			"pfNames": []interface{}{"p0#0-7"}, "devices": []interface{}{"101e"}}, ""},
	}
	for _, tt := range tests {
		if got := skipReason(tt.selectors, netDir, pciDir); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// createPCIDevice adds a device to a fake /sys/bus/pci/devices tree. An empty
// driver leaves the device unbound.
func createPCIDevice(t *testing.T, dir, addr, vendor, device, driver string) {
	t.Helper()
	path := filepath.Join(dir, addr)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, id := range map[string]string{"vendor": vendor, "device": device} {
		if err := os.WriteFile(filepath.Join(path, name), []byte("0x"+id+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if driver != "" {
		if err := os.Symlink("../../../../bus/pci/drivers/"+driver, filepath.Join(path, "driver")); err != nil {
			t.Fatalf("symlink driver: %v", err)
		}
	}
}

func createSriovPF(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name, "device")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(path, "sriov_totalvfs"), []byte("8"), 0o644); err != nil {
		t.Fatalf("write sriov_totalvfs: %v", err)
	}
}
