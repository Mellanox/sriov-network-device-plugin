// Package main implements sriovdpchecker, a health check utility for the SR-IOV Network Device Plugin.
//
// This tool performs health checks by:
// 1. Reading the device plugin configuration from /etc/pcidp/config.json
// 2. Validating that all configured resources have corresponding Unix socket files
// 3. Testing connectivity to each socket to ensure the device plugin is responsive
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
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/utils"
)

const (
	// SockDir is the default directory where Kubernetes device plugin socket files are located.
	// This is the standard kubelet plugins registry directory.
	SockDir = "/var/lib/kubelet/plugins_registry"

	// DefaultConfig is the default location of the SR-IOV device plugin configuration file.
	// This file contains the resource definitions that the plugin manages.
	DefaultConfig = "/etc/pcidp/config.json"
)

// main performs comprehensive health checks for the SR-IOV device plugin.
// It validates that all configured resources have active socket connections,
// which indicates the device plugin is running and responsive.
func main() {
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
		resourcePrefix, prefixOk := resource["resourcePrefix"].(string)
		if !prefixOk {
			// If resourcePrefix is not present, use an empty string as default
			resourcePrefix = ""
		}

		if resourcePrefix != "" && !utils.ValidResourcePrefix(resourcePrefix) {
			fmt.Println("Invalid resource prefix")
			os.Exit(1)
		}

		if nameOk {
			if !utils.ValidResourceName(resourceName) {
				fmt.Printf("Invalid resource name: %s\n", resourceName)
				os.Exit(1)
			}
			// Construct the socket file name using the naming convention:
			// <resourcePrefix>_<resourceName>.sock
			formattedName := fmt.Sprintf("%s_%s.sock", resourcePrefix, resourceName)
			filePath := filepath.Join(SockDir, formattedName)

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
			conn.Close()
		} else {
			fmt.Printf("Could not find resourceName in resource configuration.\n")
			os.Exit(1)
		}
	}

	// If we reach here, all health checks passed successfully
	// Exit with code 0 to indicate healthy status
}
