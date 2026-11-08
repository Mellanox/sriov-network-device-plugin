// SPDX-FileCopyrightText: Copyright (c) 2023-2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package main implements sriovdpchecker, a health check utility for the SR-IOV Network Device Plugin.
//
// This tool performs health checks by:
//  1. Reading the device plugin configuration from /etc/pcidp/config.json
//  2. For each resource, checking whether one of its configured PFs and a PCI device
//     matching its vendors, devices and drivers are present on this node
//  3. For resources with both, validating that the corresponding Unix socket file
//     exists and is responsive
//
// The checker is typically used as a Docker HEALTHCHECK command to monitor
// the health status of the SR-IOV device plugin container.
//
// Exit codes:
//   - 0: All checks passed, device plugin is healthy
//   - 1: One or more checks failed, device plugin is unhealthy
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/types"
	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/utils"
)

const (
	// defaultResourcePrefix must match the default of the sriovdp
	// -resource-prefix flag (flagInit in cmd/sriovdp/main.go).
	defaultResourcePrefix = "intel.com"

	// DefaultConfig is the default location of the SR-IOV device plugin configuration file.
	// This file contains the resource definitions that the plugin manages.
	DefaultConfig = "/etc/pcidp/config.json"

	// sysClassNetDir contains network interfaces on the node.
	sysClassNetDir = "/sys/class/net"

	// pciDevicesDir contains PCI devices on the node.
	pciDevicesDir = "/sys/bus/pci/devices"
)

// main performs comprehensive health checks for the SR-IOV device plugin.
// It validates that all configured resources have active socket connections,
// which indicates the device plugin is running and responsive.
func main() {
	cliPrefix := flag.String("resource-prefix", defaultResourcePrefix,
		"resource name prefix sriovdp runs with; must match its -resource-prefix flag")
	flag.Parse()
	sockDir := socketDir(types.SockDir, types.DeprecatedSockDir)

	// Read and parse the device plugin configuration file
	data, err := os.ReadFile(DefaultConfig)
	if err != nil {
		fmt.Printf("Error reading config.json file: %v\n", err)
		os.Exit(1)
	}

	var jsonData map[string]interface{}

	// Unmarshal the JSON configuration data into a map for processing
	err = json.Unmarshal(data, &jsonData)
	if err != nil {
		fmt.Printf("Error unmarshaling JSON data: %v\n", err)
		os.Exit(1)
	}

	// Extract the resourceList array from the configuration
	resourceList, ok := jsonData["resourceList"].([]interface{})
	if !ok {
		fmt.Println("Error: 'resourceList' not found in JSON data or has incorrect format.")
		os.Exit(1)
	}

	// Iterate through each configured resource and perform health checks
	for _, resourceObj := range resourceList {
		resource, ok := resourceObj.(map[string]interface{})
		if !ok {
			fmt.Println("Error: Resource object has incorrect format.")
			os.Exit(1)
		}

		// Extract resource name and optional prefix from configuration
		resourceName, nameOk := resource["resourceName"].(string)
		resourcePrefix, _ := resource["resourcePrefix"].(string)

		if resourcePrefix != "" && !utils.ValidResourcePrefix(resourcePrefix) {
			fmt.Println("Invalid resource prefix")
			os.Exit(1)
		}

		if nameOk {
			if !utils.ValidResourceName(resourceName) {
				fmt.Printf("Invalid resource name: %s\n", resourceName)
				os.Exit(1)
			}

			// Skip resources that cannot have devices on this node. Each probe
			// re-checks, so a resource whose devices appear later fails until
			// sriovdp restarts and serves it.
			if reason := skipReason(resource["selectors"], sysClassNetDir, pciDevicesDir); reason != "" {
				fmt.Printf("Skipping resource %s: %s\n", resourceName, reason)
				continue
			}
			// Construct the socket file name using the naming convention:
			// <resourcePrefix>_<resourceName>.sock
			formattedName := fmt.Sprintf("%s_%s.sock", socketPrefix(resourcePrefix, *cliPrefix), resourceName)
			filePath := filepath.Join(sockDir, formattedName)

			// Verify that the socket file exists on the filesystem
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				fmt.Printf("Error: File %s does not exist.\n", filePath)
				os.Exit(1)
			}

			// Test connectivity to the Unix domain socket to ensure the plugin is responsive
			// This verifies that the device plugin is actively listening on the socket
			conn, err := net.Dial("unix", filePath)
			if err != nil {
				fmt.Printf("Socket %s is not in the CONNECTED state: %v\n", formattedName, err)
				os.Exit(1)
			}

			// Close the test connection immediately after successful connection
			_ = conn.Close()
		} else {
			fmt.Printf("Could not find resourceName in resource configuration.\n")
			os.Exit(1)
		}
	}

	// If we reach here, all health checks passed successfully
	// Exit with code 0 to indicate healthy status
}

// socketPrefix returns the prefix of a resource's socket name
func socketPrefix(resourcePrefix, cliPrefix string) string {
	if resourcePrefix != "" {
		return resourcePrefix
	}
	return cliPrefix
}

// socketDir returns the directory sriovdp creates its sockets in
func socketDir(registryDir, deprecatedDir string) string {
	if utils.DetectPluginWatchMode(registryDir) {
		return registryDir
	}
	return deprecatedDir
}

// skipReason returns why a resource with these selectors has no devices on
// this node, or "" if the resource must be checked.
func skipReason(selectors interface{}, netDir, pciDir string) string {
	if !selectorsHaveLocalPF(selectors, netDir) {
		return "none of its configured PFs are present on this node."
	}
	if !selectorsHaveLocalDevice(selectors, pciDir) {
		return "no device on this node matches its vendors, devices and drivers."
	}
	return ""
}

// selectorsHaveLocalPF reports whether selectors have an SR-IOV PF on this node.
// Selectors without pfNames remain applicable.
func selectorsHaveLocalPF(selectors interface{}, netDir string) bool {
	return anySelector(selectors, func(selector map[string]interface{}) bool {
		return selectorHasLocalPF(selector, netDir)
	})
}

// selectorsHaveLocalDevice reports whether selectors match a PCI device on this node.
// Selectors without vendors, devices and drivers remain applicable.
func selectorsHaveLocalDevice(selectors interface{}, pciDir string) bool {
	return anySelector(selectors, func(selector map[string]interface{}) bool {
		return selectorHasLocalDevice(selector, pciDir)
	})
}

// anySelector reports whether match holds for selectors, which is one selector
// object or a list of them.
func anySelector(selectors interface{}, match func(map[string]interface{}) bool) bool {
	switch selectors := selectors.(type) {
	case map[string]interface{}:
		return match(selectors)
	case []interface{}:
		if len(selectors) == 0 {
			return true
		}
		for _, selector := range selectors {
			selectorMap, ok := selector.(map[string]interface{})
			if !ok || match(selectorMap) {
				return true
			}
		}
		return false
	default:
		// Keep checking when the configuration cannot be interpreted.
		return true
	}
}

// selectorHasLocalDevice reports whether a selector has no vendors, devices and
// drivers, or a PCI device on this node matches all of the ones it sets. It
// compares IDs and driver names the way sriovdp does, and like sriovdp it
// ignores devices without a driver.
func selectorHasLocalDevice(selector map[string]interface{}, pciDir string) bool {
	vendors, _ := selector["vendors"].([]interface{})
	devices, _ := selector["devices"].([]interface{})
	drivers, _ := selector["drivers"].([]interface{})
	if len(vendors) == 0 && len(devices) == 0 && len(drivers) == 0 {
		return true
	}

	entries, err := os.ReadDir(pciDir)
	if err != nil {
		// Keep checking when sysfs cannot be read.
		return true
	}
	for _, entry := range entries {
		dir := filepath.Join(pciDir, entry.Name())
		driver, err := pciDriver(dir)
		if os.IsNotExist(err) {
			continue
		}
		vendor, vendorErr := pciID(dir, "vendor")
		device, deviceErr := pciID(dir, "device")
		if err != nil || vendorErr != nil || deviceErr != nil {
			// Keep checking when a device cannot be inspected.
			return true
		}
		if selected(vendors, vendor) && selected(devices, device) && selected(drivers, driver) {
			return true
		}
	}
	return false
}

// selected reports whether a selector list is empty or contains value. Entries
// that are not strings match, so an unexpected config keeps being checked.
func selected(list []interface{}, value string) bool {
	return len(list) == 0 || slices.ContainsFunc(list, func(item interface{}) bool {
		s, ok := item.(string)
		return !ok || s == value
	})
}

// pciID returns a PCI ID such as the vendor in sriovdp's form: lowercase hex
// without 0x, for example "15b3".
func pciID(dir, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(string(data))), "0x"), nil
}

// pciDriver returns the name of the driver a PCI device is bound to.
func pciDriver(dir string) (string, error) {
	link, err := os.Readlink(filepath.Join(dir, "driver"))
	if err != nil {
		return "", err
	}
	return filepath.Base(link), nil
}

// selectorHasLocalPF reports whether a selector has no pfNames or names a local SR-IOV PF.
func selectorHasLocalPF(selector map[string]interface{}, netDir string) bool {
	pfNames, ok := selector["pfNames"].([]interface{})
	if !ok || len(pfNames) == 0 {
		return true
	}

	interfaces, err := os.ReadDir(netDir)
	if err != nil {
		// Keep checking when sysfs cannot be read.
		return true
	}

	for _, entry := range pfNames {
		pfName, ok := entry.(string)
		if !ok {
			return true
		}
		baseName, _, _ := strings.Cut(pfName, "#")
		for _, iface := range interfaces {
			// Match the device plugin's case-insensitive PF selector.
			if strings.EqualFold(iface.Name(), baseName) {
				_, err := os.Stat(filepath.Join(netDir, iface.Name(), "device", "sriov_totalvfs"))
				if err == nil {
					return true
				}
				if !os.IsNotExist(err) {
					// Keep checking when the PF cannot be inspected.
					return true
				}
			}
		}
	}

	return false
}
