package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

const (
	// SockDir is the default directory for the socket files
	SockDir = "/var/lib/kubelet/plugins_registry"
	// DefaultConfig is the default location of the config.json file
	DefaultConfig = "/etc/pcidp/config.json"
)

func main() {
	// Read the config.json file
	data, err := os.ReadFile(DefaultConfig)
	if err != nil {
		fmt.Printf("Error reading config.json file: %v\n", err)
		os.Exit(1)
	}
	var jsonData map[string]interface{}

	// Unmarshal the JSON data into a map
	err = json.Unmarshal(data, &jsonData)
	if err != nil {
		fmt.Printf("Error unmarshaling JSON data: %v\n", err)
		os.Exit(1)
	}
	resourceList, ok := jsonData["resourceList"].([]interface{})
	if !ok {
		fmt.Println("Error: 'resourceList' not found in JSON data or has incorrect format.")
		os.Exit(1)
	}
	for _, resourceObj := range resourceList {
		resource, ok := resourceObj.(map[string]interface{})
		if !ok {
			fmt.Println("Error: Resource object has incorrect format.")
			os.Exit(1)
		}
		resourceName, nameOk := resource["resourceName"].(string)
		resourcePrefix, prefixOk := resource["resourcePrefix"].(string)
		if !prefixOk {
			// If resourcePrefix is not present, use an empty string
			resourcePrefix = ""
		}
		if nameOk {
			formattedName := fmt.Sprintf("%s_%s.sock", resourcePrefix, resourceName)
			filePath := filepath.Join(SockDir, formattedName)

			// Check if the file exists
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				fmt.Printf("Error: File %s does not exist.\n", filePath)
				os.Exit(1)
			}

			// Check the connection state using Go's net package
			conn, err := net.Dial("unix", filePath)
			if err != nil {
				fmt.Printf("Socket %s is not in the CONNECTED state: %v\n", formattedName, err)
				os.Exit(1)
			}
			conn.Close()
		} else {
			fmt.Printf("Could not find resourceName.\n")
			os.Exit(1)
		}
	}
}
