/*
 * SPDX-FileCopyrightText: Copyright (c) 2022 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package infoprovider

import (
	"os"

	"github.com/golang/glog"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/types"
)

const (
	vhostNetDevicePath = "/dev/vhost-net"
	tunDevicePath      = "/dev/net/tun"
)

var (
	// HostNet variable for vhost-net device path
	// used to check path for unit-tests
	HostNet = vhostNetDevicePath
	// HostTun variable for tun device path
	// used to check path for unit-tests
	HostTun = tunDevicePath
)

/*
VhostNetInfoProvider wraps any DeviceInfoProvider and adds a vhost-net device
*/
type vhostNetInfoProvider struct {
}

// NewVhostNetInfoProvider returns a new Vhost Information Provider
func NewVhostNetInfoProvider() types.DeviceInfoProvider {
	return &vhostNetInfoProvider{}
}

// VhostNetDeviceExist returns true if /dev/vhost-net exists
func VhostNetDeviceExist() bool {
	_, err := os.Stat(HostNet)
	return err == nil
}

// GetVhostNetDeviceSpec returns an instance of DeviceSpec for vhost-net
func getVhostNetDeviceSpec() []*pluginapi.DeviceSpec {
	return []*pluginapi.DeviceSpec{{
		HostPath:      vhostNetDevicePath,
		ContainerPath: vhostNetDevicePath,
		Permissions:   rwPermissions,
	}}
}

// TunDeviceExist returns true if /dev/net/tun exists
func tunDeviceExist() bool {
	_, err := os.Stat(HostTun)
	return err == nil
}

// GetTunDeviceSpec returns an instance of DeviceSpec for Tun
func getTunDeviceSpec() []*pluginapi.DeviceSpec {
	return []*pluginapi.DeviceSpec{{
		HostPath:      tunDevicePath,
		ContainerPath: tunDevicePath,
		Permissions:   rwPermissions,
	}}
}

// *****************************************************************
/* DeviceInfoProvider Interface */

func (ip *vhostNetInfoProvider) GetName() string {
	return "vhost"
}

func (ip *vhostNetInfoProvider) GetDeviceSpecs() []*pluginapi.DeviceSpec {
	if !VhostNetDeviceExist() {
		glog.Errorf("GetDeviceSpecs(): /dev/vhost-net doesn't exist")
		return nil
	}
	deviceSpec := getVhostNetDeviceSpec()

	if !tunDeviceExist() {
		glog.Errorf("GetDeviceSpecs(): /dev/net/tun doesn't exist")
		return nil
	}
	deviceSpec = append(deviceSpec, getTunDeviceSpec()...)

	return deviceSpec
}

func (ip *vhostNetInfoProvider) GetEnvVal() types.AdditionalInfo {
	envs := make(map[string]string, 0)
	envs["net-mount"] = vhostNetDevicePath
	envs["tun-mount"] = tunDevicePath

	return envs
}

func (ip *vhostNetInfoProvider) GetMounts() []*pluginapi.Mount {
	return nil
}

// *****************************************************************
