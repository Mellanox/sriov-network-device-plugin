package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	CDImocks "github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/cdi/mocks"
	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/types"
	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/types/mocks"
	"github.com/k8snetworkplumbingwg/sriov-network-device-plugin/pkg/utils"
)

var _ = Describe("Server", func() {
	Describe("creating new instance of resource server", func() {
		Context("valid arguments are passed", func() {
			var rs *resourceServer
			rp := mocks.ResourcePool{}
			BeforeEach(func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp.On("GetResourceName").Return("fakename")
			})
			It("should have the properties correctly assigned when plugin watcher enabled", func() {
				// Create ResourceServer with plugin watch mode enabled
				obj := NewResourceServer("fakeprefix", "fakesuffix", true, false, &rp)
				rs = obj.(*resourceServer)
				Expect(rs.resourcePool.GetResourceName()).To(Equal("fakename"))
				Expect(rs.resourceNamePrefix).To(Equal("fakeprefix"))
				Expect(rs.endPoint).To(Equal("fakeprefix_fakename.fakesuffix"))
				Expect(rs.pluginWatch).To(BeTrue())
				Expect(rs.sockPath).To(Equal(filepath.Join(types.SockDir, "fakeprefix_fakename.fakesuffix")))
			})
			It("should have the properties correctly assigned when plugin watcher disabled", func() {
				// Create ResourceServer with plugin watch mode disabled
				obj := NewResourceServer("fakeprefix", "fakesuffix", false, false, &rp)
				rs = obj.(*resourceServer)
				Expect(rs.resourcePool.GetResourceName()).To(Equal("fakename"))
				Expect(rs.resourceNamePrefix).To(Equal("fakeprefix"))
				Expect(rs.endPoint).To(Equal("fakeprefix_fakename.fakesuffix"))
				Expect(rs.pluginWatch).To(BeFalse())
				Expect(rs.sockPath).To(Equal(filepath.Join(types.DeprecatedSockDir,
					"fakeprefix_fakename.fakesuffix")))
			})
		})
	})
	DescribeTable("registering with Kubelet",
		func(shouldRunServer, shouldEnablePluginWatch, shouldServerFail, shouldFail bool) {
			t := GinkgoT()
			var err error
			fs := &utils.FakeFilesystem{}
			defer fs.Use()()
			rp := mocks.ResourcePool{}
			rp.On("Probe").Return(false)
			rp.On("GetResourceName").Return("fakename")
			rp.On("CleanDeviceInfoFile", "fakeprefix").Return(nil)

			// Use faked dir as socket dir
			types.SockDir = fs.RootDir
			types.DeprecatedSockDir = fs.RootDir

			obj := NewResourceServer("fakeprefix", "fakesuffix", shouldEnablePluginWatch, false, &rp)
			rs := obj.(*resourceServer)

			registrationServer := createFakeRegistrationServer(fs.RootDir,
				"fakeprefix_fakename.fakesuffix", shouldServerFail, shouldEnablePluginWatch)

			if shouldRunServer {
				if shouldEnablePluginWatch {
					_ = rs.Start()
					rp.AssertCalled(t, "CleanDeviceInfoFile", "fakeprefix")
				} else {
					_ = os.MkdirAll(pluginapi.DevicePluginPath, 0755)
					registrationServer.start()
				}
			}
			if shouldEnablePluginWatch {
				err = registrationServer.registerPlugin()
			} else {
				err = rs.register()
			}
			if shouldFail {
				Expect(err).To(HaveOccurred())
			} else {
				Expect(err).NotTo(HaveOccurred())
			}
			if shouldRunServer {
				if shouldEnablePluginWatch {
					rs.grpcServer.Stop()
				} else {
					registrationServer.stop()
				}
			}
		},
		Entry("when can't connect to Kubelet should fail", false, false, true, true),
		Entry("when device plugin unable to register with Kubelet should fail", true, false, true, true),
		Entry("when Kubelet unable to register with device plugin should fail", true, true, true, true),
		Entry("successfully shouldn't fail", true, false, false, false),
		Entry("successfully shouldn't fail with plugin watcher enabled", true, true, false, false),
	)
	Describe("initializating server", func() {
		Context("in all scenarios", func() {
			var err error
			BeforeEach(func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com")
				rs := NewResourceServer("fakeprefix", "fakesuffix", true, false, &rp).(*resourceServer)
				err = rs.Init()
			})
			It("should never fail", func() {
				Expect(err).NotTo(HaveOccurred())
			})
		})
	})
	Describe("resource server lifecycle", func() {
		// integration-like test for the resource server (positive cases)
		var (
			fakeConf *types.ResourceConfig
			fs       *utils.FakeFilesystem
		)
		t := GinkgoT()
		BeforeEach(func() {
			var selectors json.RawMessage
			err := selectors.UnmarshalJSON([]byte(`[{"devices": ["fakeid"]}]`))
			Expect(err).NotTo(HaveOccurred())

			fakeConf = &types.ResourceConfig{
				ResourceName: "fake",
				Selectors:    &selectors,
			}
			fs = &utils.FakeFilesystem{}
		})
		Context("starting, restarting and stopping the resource server", func() {
			It("should not fail and messages should be received on the channels", func() {
				defer fs.Use()()
				// Use faked dir as socket dir
				types.DeprecatedSockDir = fs.RootDir
				rp := mocks.ResourcePool{}
				rp.On("GetConfig").Return(fakeConf).
					On("GetResourceName").Return("fake.com").
					On("DiscoverDevices").Return(nil).
					On("GetDevices").Return(map[string]*pluginapi.Device{}).
					On("Probe").Return(true).
					On("CleanDeviceInfoFile", "fake").Return(nil)

				// Create ResourceServer with plugin watch mode disabled
				rs := NewResourceServer("fake", "fake", false, false, &rp).(*resourceServer)

				registrationServer := createFakeRegistrationServer(fs.RootDir,
					"fake_fake.com.fake", false, false)
				_ = os.MkdirAll(pluginapi.DevicePluginPath, 0755)

				registrationServer.start()
				defer registrationServer.stop()

				err := rs.Start()
				Expect(err).NotTo(HaveOccurred())

				err = rs.restart()
				Expect(err).NotTo(HaveOccurred())
				Eventually(rs.termSignal).WithTimeout(time.Second * 10).Should(Receive())

				go func() {
					rp.On("CleanDeviceInfoFile", "fake").Return(nil)
					err := rs.Stop()
					Expect(err).NotTo(HaveOccurred())
					rp.AssertCalled(t, "CleanDeviceInfoFile", "fake")
				}()
				Eventually(rs.termSignal).WithTimeout(time.Second * 10).Should(Receive())
				Eventually(rs.stopWatcher).WithTimeout(time.Second * 10).Should(Receive())
			})

			It("should not fail and messages should be received on the channels", func() {
				defer fs.Use()()
				// Use faked dir as socket dir
				types.SockDir = fs.RootDir

				rp := mocks.ResourcePool{}
				rp.On("GetConfig").Return(fakeConf).
					On("GetResourceName").Return("fake.com").
					On("DiscoverDevices").Return(nil).
					On("GetDevices").Return(map[string]*pluginapi.Device{}).
					On("Probe").Return(true).
					On("CleanDeviceInfoFile", "fake").Return(nil)
				// Create ResourceServer with plugin watch mode enabled
				rs := NewResourceServer("fake", "fake", true, false, &rp).(*resourceServer)

				registrationServer := createFakeRegistrationServer(fs.RootDir,
					"fake_fake.com.fake", false, true)
				err := rs.Start()
				Expect(err).NotTo(HaveOccurred())

				err = registrationServer.registerPlugin()
				Expect(err).NotTo(HaveOccurred())

				go func() {
					rp.On("CleanDeviceInfoFile", "fake").Return(nil)
					err := rs.Stop()
					Expect(err).NotTo(HaveOccurred())
					rp.AssertCalled(t, "CleanDeviceInfoFile", "fake")
				}()
				Eventually(rs.termSignal).WithTimeout(time.Second * 10).Should(Receive())
			})
		})
		Context("starting, watching and stopping the resource server", func() {
			It("should not fail and messages should be received on the channels", func() {
				defer fs.Use()()
				// Use faked dir as socket dir
				types.DeprecatedSockDir = fs.RootDir
				rp := mocks.ResourcePool{}
				rp.On("GetConfig").Return(fakeConf).
					On("GetResourceName").Return("fake.com").
					On("DiscoverDevices").Return(nil).
					On("GetDevices").Return(map[string]*pluginapi.Device{}).
					On("Probe").Return(true).
					On("CleanDeviceInfoFile", "fake").Return(nil)

				// Create ResourceServer with plugin watch mode disabled
				rs := NewResourceServer("fake", "fake", false, false, &rp).(*resourceServer)

				registrationServer := createFakeRegistrationServer(fs.RootDir,
					"fake_fake.com.fake", false, false)
				_ = os.MkdirAll(pluginapi.DevicePluginPath, 0755)

				registrationServer.start()
				defer registrationServer.stop()

				// start server to register with fake kubelet
				err := rs.Start()
				Expect(err).NotTo(HaveOccurred())

				// run socket watcher in background as in real-life
				go rs.Watch()

				// sleep 1 second to let watcher perform at least a single socket-file check
				time.Sleep(time.Second)
				err = rs.Stop()
				Expect(err).NotTo(HaveOccurred())
				Eventually(rs.termSignal).WithTimeout(time.Second * 10).Should(Receive())
			})
		})
	})

	DescribeTable("allocating a device whose IOMMU group may have a VFIO-bound peer",
		func(hasVfioProvider bool, driver, peerDriver string, shouldFail bool) {
			const addr = "0000:01:10.0"
			fs := &utils.FakeFilesystem{
				Dirs: []string{
					"sys/bus/pci/devices/" + addr, "sys/bus/pci/devices/0000:01:10.1",
					"sys/kernel/iommu_groups/1/devices",
				},
				Symlinks: map[string]string{
					"sys/bus/pci/devices/" + addr + "/iommu_group":   "../../../../kernel/iommu_groups/1",
					"sys/kernel/iommu_groups/1/devices/" + addr:      "../../../../bus/pci/devices/" + addr,
					"sys/kernel/iommu_groups/1/devices/0000:01:10.1": "../../../../bus/pci/devices/0000:01:10.1",
					"sys/bus/pci/devices/0000:01:10.1/iommu_group":   "../../../../kernel/iommu_groups/1",
					"sys/bus/pci/devices/0000:01:10.1/driver":        "../../../../bus/pci/drivers/" + peerDriver,
				},
			}
			if driver != "" {
				fs.Symlinks["sys/bus/pci/devices/"+addr+"/driver"] = "../../../../bus/pci/drivers/" + driver
			}
			defer fs.Use()()

			envs := map[string]types.AdditionalInfo{"generic": {"deviceID": addr}}
			if hasVfioProvider {
				envs["vfio"] = types.AdditionalInfo{"mount": "/dev/vfio/vfio"}
			}
			pciDev := &mocks.PciDevice{}
			pciDev.On("GetPciAddr").Return(addr).
				On("GetEnvVal").Return(envs)
			rp := &poolWithDevices{
				ResourcePool: &mocks.ResourcePool{},
				devices:      map[string]types.HostDevice{addr: pciDev},
			}
			rp.ResourcePool.(*mocks.ResourcePool).
				On("GetResourceName").Return("fake.com").
				On("GetDevices").Return(map[string]*pluginapi.Device{addr: {ID: addr, Health: "Healthy"}}).
				On("GetDeviceSpecs", []string{addr}).Return([]*pluginapi.DeviceSpec{}).
				On("GetEnvs", "fake.com", []string{addr}).Return(map[string]string{}, nil).
				On("GetMounts", []string{addr}).Return([]*pluginapi.Mount{}).
				On("StoreDeviceInfoFile", "fake.com", []string{addr}).Return(nil)

			rs := NewResourceServer("fake.com", "fake", true, false, rp).(*resourceServer)
			resp, err := rs.Allocate(context.TODO(), &pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{addr}}},
			})

			if shouldFail {
				Expect(err).To(HaveOccurred())
				Expect(resp).To(BeNil())
			} else {
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.GetContainerResponses()).To(HaveLen(1))
			}
		},
		Entry("vfio-pci device, peer bound to vfio-pci", true, "vfio-pci", "vfio-pci", true),
		Entry("vfio-pci device, peer bound to a host driver", true, "vfio-pci", "mlx5_core", false),
		Entry("device rebound to a vfio-pci variant driver, peer bound to vfio-pci", true, "mlx5_vfio_pci", "vfio-pci", true),
		Entry("device no longer bound to a driver, peer bound to vfio-pci", true, "", "vfio-pci", true),
		Entry("device without the vfio info provider, peer bound to vfio-pci", false, "mlx5_core", "vfio-pci", false),
	)

	DescribeTable("allocating",
		func(req *pluginapi.AllocateRequest, expectedRespLength int, shouldFail bool) {
			rp := mocks.ResourcePool{}
			rp.On("GetResourceName").
				Return("fake.com").
				On("GetDevices").
				Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).
				On("GetDeviceFiles").
				Return(map[string]string{"00:00.01": "/dev/fake"}).
				On("GetDeviceSpecs", []string{"00:00.01"}).
				Return([]*pluginapi.DeviceSpec{{ContainerPath: "/dev/fake", HostPath: "/dev/fake", Permissions: "rw"}}).
				On("GetEnvs", "fake.com", []string{"00:00.01"}).
				Return(map[string]string{"PCIDEVICE_FAKE_COM_FAKE_INFO": "{\"00:00.01\":{\"netdevice\":{\"pci\":\"00:00.01\"}}}"}, nil).
				On("GetMounts", []string{"00:00.01"}).
				Return([]*pluginapi.Mount{{ContainerPath: "/dev/fake", HostPath: "/dev/fake", ReadOnly: false}}).
				On("StoreDeviceInfoFile", "fake.com", []string{"00:00.01"}).
				Return(nil)

			rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)

			resp, err := rs.Allocate(context.TODO(), req)

			Expect(resp.GetContainerResponses()).To(HaveLen(expectedRespLength))
			// The response is redacted only in the log, never in what the workload gets.
			for _, cr := range resp.GetContainerResponses() {
				Expect(cr.Envs).To(HaveKeyWithValue("PCIDEVICE_FAKE_COM_FAKE_INFO",
					"{\"00:00.01\":{\"netdevice\":{\"pci\":\"00:00.01\"}}}"))
			}

			if shouldFail {
				// The error names only the unknown ID, and nothing is
				// written for a container that was checked before it.
				Expect(err).To(MatchError(ContainSubstring("[00:00.02]")))
				Expect(resp).To(BeNil())
				rp.AssertNotCalled(GinkgoT(), "StoreDeviceInfoFile", mock.Anything, mock.Anything)
			} else {
				Expect(err).NotTo(HaveOccurred())
			}
		},
		Entry("allocating successfully 1 deviceID",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{"00:00.01"}}},
			},
			1,
			false,
		),
		Entry("allocating deviceID that does not exist",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{"00:00.02"}}},
			},
			0,
			true,
		),
		Entry("allocating a deviceID that exists with one that does not",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{"00:00.01", "00:00.02"}}},
			},
			0,
			true,
		),
		Entry("allocating a deviceID that does not exist in a later container",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{
					{DevicesIDs: []string{"00:00.01"}},
					{DevicesIDs: []string{"00:00.02"}},
				},
			},
			0,
			true,
		),
		Entry("empty AllocateRequest", &pluginapi.AllocateRequest{}, 0, false),
	)
	Describe("redacting an allocate response for logging", func() {
		It("should replace env values in a copy and leave the response unchanged", func() {
			info := `{"00:00.01":{"extra":{"token":"s3cr3t"}}}`
			devices := []*pluginapi.DeviceSpec{{ContainerPath: "/dev/fake", HostPath: "/dev/fake", Permissions: "rw"}}
			resp := &pluginapi.AllocateResponse{ContainerResponses: []*pluginapi.ContainerAllocateResponse{{
				Envs:    map[string]string{"PCIDEVICE_FAKE_COM_FAKE_INFO": info},
				Devices: devices,
			}}}

			redacted := redactEnvs(resp)

			Expect(redacted.ContainerResponses).To(HaveLen(1))
			Expect(redacted.ContainerResponses[0].Envs).To(Equal(map[string]string{"PCIDEVICE_FAKE_COM_FAKE_INFO": "<redacted>"}))
			Expect(redacted.ContainerResponses[0].Devices).To(Equal(devices))
			Expect(fmt.Sprintf("%+v", redacted)).NotTo(ContainSubstring("s3cr3t"))
			Expect(resp.ContainerResponses[0].Envs).To(HaveKeyWithValue("PCIDEVICE_FAKE_COM_FAKE_INFO", info))
		})
	})
	DescribeTable("allocating with CDI",
		func(req *pluginapi.AllocateRequest, expectedRespLength int, shouldFail bool) {
			rp := mocks.ResourcePool{}
			rp.On("GetResourceName").
				Return("fake.com").
				On("GetDevices").
				Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).
				On("GetDeviceFiles").
				Return(map[string]string{"00:00.01": "/dev/fake"}).
				On("GetDeviceSpecs", []string{"00:00.01"}).
				Return([]*pluginapi.DeviceSpec{{ContainerPath: "/dev/fake", HostPath: "/dev/fake", Permissions: "rw"}}).
				On("GetEnvs", "fake.com", []string{"00:00.01"}).
				Return(map[string]string{"PCIDEVICE_FAKE_COM_FAKE_INFO": "{\"00:00.01\":{\"netdevice\":{\"pci\":\"00:00.01\"}}}"}, nil).
				On("GetMounts", []string{"00:00.01"}).
				Return([]*pluginapi.Mount{{ContainerPath: "/dev/fake", HostPath: "/dev/fake", ReadOnly: false}}).
				On("GetCDIName").
				Return("fake.com").
				On("StoreDeviceInfoFile", "fake.com", []string{"00:00.01"}).
				Return(nil)

			rs := NewResourceServer("fake.com", "fake", true, true, &rp).(*resourceServer)

			cdi := &CDImocks.CDI{}
			cdi.On("CreateCDISpecForPool", "fake.com", &rp).Return(nil).Twice().
				On("CreateContainerAnnotations", []string{"00:00.01"}, "fake.com", "fake.com").
				Return(map[string]string{"00:00.01": "fake.com/net=00:00.01"}, nil)
			rs.cdi = cdi

			resp, err := rs.Allocate(context.TODO(), req)

			Expect(resp.GetContainerResponses()).To(HaveLen(expectedRespLength))

			if shouldFail {
				Expect(err).To(HaveOccurred())
			} else {
				Expect(err).NotTo(HaveOccurred())
			}
		},
		Entry("allocating successfully 1 deviceID",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{"00:00.01"}}},
			},
			1,
			false,
		),
		Entry("allocating deviceID that does not exist",
			&pluginapi.AllocateRequest{
				ContainerRequests: []*pluginapi.ContainerAllocateRequest{{DevicesIDs: []string{"00:00.02"}}},
			},
			0,
			true,
		),
		Entry("empty AllocateRequest", &pluginapi.AllocateRequest{}, 0, false),
	)
	Describe("running PreStartContainer", func() {
		It("should not fail", func() {
			rs := &resourceServer{}
			resp, err := rs.PreStartContainer(context.TODO(), nil)
			Expect(resp).NotTo(BeNil())
			Expect(err).NotTo(HaveOccurred())
		})
	})
	Describe("running GetDevicePluginOptions", func() {
		It("should not fail", func() {
			rs := &resourceServer{}
			resp, err := rs.GetDevicePluginOptions(context.TODO(), nil)
			Expect(resp).NotTo(BeNil())
			Expect(err).NotTo(HaveOccurred())
		})
	})
	Describe("ListAndWatch", func() {
		Context("when first Send call in DevicePlugin_ListAndWatch failed", func() {
			It("should fail", func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).Once()

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)
				rs.sockPath = fs.RootDir

				lwSrv := &fakeListAndWatchServer{
					resourceServer: rs,
					sendCallToFail: 1,
				}

				err := rs.ListAndWatch(&pluginapi.Empty{}, lwSrv)
				Expect(err).To(HaveOccurred())
			})
		})
		Context("when Send call in DevicePlugin_ListAndWatch breaks", func() {
			It("should receive not fail", func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).Once().
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.02": {ID: "00:00.02", Health: "Healthy"}}).Once()

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)
				rs.sockPath = fs.RootDir

				lwSrv := &fakeListAndWatchServer{
					resourceServer: rs,
					sendCallToFail: 2,
					updates:        make(chan bool),
				}

				// run ListAndWatch which will send initial update
				var err error
				go func() {
					err = rs.ListAndWatch(&pluginapi.Empty{}, lwSrv)
					// because DevicePlugin_ListAndWatch breaks...
					Expect(err).To(HaveOccurred())
				}()

				// wait for the initial update to reach ListAndWatchServer
				Eventually(lwSrv.updates).WithTimeout(time.Second * 30).Should(Receive())
				// this time it should break
				rs.updateSignal <- true
				Eventually(lwSrv.updates).WithTimeout(time.Second * 30).ShouldNot(Receive())
			})
		})

		Context("when received multiple update requests and then the term signal", func() {
			It("should receive not fail", func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).Once().
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.02": {ID: "00:00.02", Health: "Healthy"}}).Once()

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)
				rs.sockPath = fs.RootDir

				lwSrv := &fakeListAndWatchServer{
					resourceServer: rs,
					sendCallToFail: 0, // no failures on purpose
					updates:        make(chan bool),
				}

				// run ListAndWatch which will send initial update
				var err error
				go func() {
					err = rs.ListAndWatch(&pluginapi.Empty{}, lwSrv)
					Expect(err).NotTo(HaveOccurred())
				}()

				// wait for the initial update to reach ListAndWatchServer
				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())

				// send another set of updates and wait for the ListAndWatchServer
				rs.updateSignal <- true
				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())

				// finally send term signal
				rs.termSignal <- true
			})
		})
		Context("when CDI is enabled", func() {
			It("should not fail", func() {
				fs := &utils.FakeFilesystem{}
				defer fs.Use()()
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}}).Twice().
					On("GetResourcePrefix").Return("fake.com").Twice()

				rs := NewResourceServer("fake.com", "fake", true, true, &rp).(*resourceServer)
				rs.sockPath = fs.RootDir

				cdi := &CDImocks.CDI{}
				cdi.On("CreateCDISpecForPool", "fake.com", &rp).Return(nil).Twice()
				rs.cdi = cdi

				lwSrv := &fakeListAndWatchServer{
					resourceServer: rs,
					sendCallToFail: 0, // no failures on purpose
					updates:        make(chan bool),
				}

				// run ListAndWatch which will send initial update
				var err error
				go func() {
					err = rs.ListAndWatch(&pluginapi.Empty{}, lwSrv)
					Expect(err).NotTo(HaveOccurred())
				}()

				// wait for the initial update to reach ListAndWatchServer
				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())

				// send another set of updates and wait for the ListAndWatchServer
				rs.updateSignal <- true
				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())

				// finally send term signal
				rs.termSignal <- true
			})
		})
		Context("when a terminate signal sent to an earlier server is pending", func() {
			It("should ignore it and keep the stream open", func() {
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}})

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)
				rs.termSignal <- true // not consumed by any ListAndWatch

				lwSrv := &fakeListAndWatchServer{resourceServer: rs, updates: make(chan bool)}
				done := make(chan error, 1)
				go func() { done <- rs.ListAndWatch(&pluginapi.Empty{}, lwSrv) }()

				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())
				Consistently(done).WithTimeout(time.Second).ShouldNot(Receive())

				rs.updateSignal <- true
				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())

				rs.termSignal <- true
				Eventually(done).WithTimeout(time.Second * 10).Should(Receive(BeNil()))
			})
		})
		Context("when the stream is closed", func() {
			It("should return", func() {
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("GetDevices").Return(map[string]*pluginapi.Device{"00:00.01": {ID: "00:00.01", Health: "Healthy"}})

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				lwSrv := &fakeListAndWatchServer{resourceServer: rs, updates: make(chan bool), ctx: ctx}
				done := make(chan error, 1)
				go func() { done <- rs.ListAndWatch(&pluginapi.Empty{}, lwSrv) }()

				Eventually(lwSrv.updates).WithTimeout(time.Second * 10).Should(Receive())
				cancel()
				Eventually(done).WithTimeout(time.Second * 10).Should(Receive(BeNil()))
			})
		})
	})

	Describe("stopping the resource server", func() {
		Context("when a terminate signal is already pending", func() {
			It("should not block", func() {
				rp := mocks.ResourcePool{}
				rp.On("GetResourceName").Return("fake.com").
					On("CleanDeviceInfoFile", "fake.com").Return(nil)

				rs := NewResourceServer("fake.com", "fake", true, false, &rp).(*resourceServer)
				rs.sockPath = filepath.Join(GinkgoT().TempDir(), "fake.sock")
				rs.termSignal <- true // not consumed by any ListAndWatch

				stopped := make(chan error, 1)
				go func() { stopped <- rs.Stop() }()
				Eventually(stopped).WithTimeout(time.Second * 5).Should(Receive(BeNil()))
			})
		})
	})
})

// poolWithDevices is a ResourcePool that also exposes its HostDevice pool, as
// ResourcePoolImpl does.
type poolWithDevices struct {
	types.ResourcePool
	devices map[string]types.HostDevice
}

func (p *poolWithDevices) GetDevicePool() map[string]types.HostDevice { return p.devices }
