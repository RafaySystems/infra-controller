// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cutil "github.com/NVIDIA/infra-controller/rest-api/common/pkg/util"
	corev1 "github.com/NVIDIA/infra-controller/rest-api/proto/core/gen/v1"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestNewAPISiteConfig(t *testing.T) {
	const siteID = "0f3a1c4e-9a53-4a8e-b1d2-6f0c2b7d9e11"

	tests := []struct {
		name       string
		siteConfig *corev1.SiteConfig
		wantJSON   string
	}{
		{
			name: "reports every configured value",
			siteConfig: &corev1.SiteConfig{
				Sitename:                        cutil.GetPtr("site-a"),
				Asn:                             65001,
				DhcpServers:                     []string{"10.0.0.2"},
				RouteServers:                    []string{"10.0.0.3", "10.0.0.4"},
				EnableRouteServers:              true,
				DenyPrefixes:                    []string{"192.168.0.0/16"},
				SiteFabricPrefixes:              []string{"10.10.0.0/16", "fd00:10::/48"},
				MaxSitePrefixesPerTenant:        8,
				VpcIsolationBehavior:            corev1.VpcIsolationBehaviorType_VPC_ISOLATION_MUTUAL,
				InitialDomainName:               cutil.GetPtr("site-a.example.com"),
				InitialDpuAgentUpgradePolicy:    cutil.GetPtr(corev1.AgentUpgradePolicy_UP_ONLY),
				AttestationEnabled:              true,
				NtpServers:                      []string{"10.0.0.5"},
				Dhcpv6ServerPreference:          cutil.GetPtr(uint32(0)),
				SiteFabricNullRoutes:            &corev1.StringList{},
				TenantPrefixOverlapEnabled:      true,
				MaxSitePrefixIsolationRules:     32,
				CommonTenantHostAsn:             cutil.GetPtr(uint32(65100)),
				HostNamingStrategy:              corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_SERIAL_NUMBER,
				VpcPeeringPolicy:                cutil.GetPtr(corev1.VpcPeeringPolicy_VPC_PEERING_POLICY_EXCLUSIVE),
				VpcPeeringPolicyOnExisting:      cutil.GetPtr(corev1.VpcPeeringPolicy_VPC_PEERING_POLICY_NONE),
				InternetL3Vni:                   100002,
				DatacenterAsn:                   65200,
				SiteGlobalVpcVni:                cutil.GetPtr(uint32(4000)),
				DefaultTenantRoutingProfileType: "INTERNAL",
				DhcpLeaseExpiryHandling:         true,
				ComputeAllocationEnforcement:    corev1.ComputeAllocationEnforcement_COMPUTE_ALLOCATION_ENFORCEMENT_ALWAYS,
				BmcRotationEnabled:              true,
				UefiRotationEnabled:             true,
				NicLockdownIkmRotationEnabled:   true,
				BmcFactoryResetOnInstanceTerminationEnabled: true,
				TpmRequired:                            true,
				Listen:                                 "127.0.0.1:1079",
				ListenOnly:                             true,
				ListenMode:                             corev1.ListenMode_LISTEN_MODE_PLAINTEXT_HTTP2,
				DatabaseUrl:                            "postgres://redacted@db.example.com:5432/nico",
				MaxDatabaseConnections:                 50,
				DatabasePoolAcquireTimeout:             durationpb.New(5 * time.Second),
				DatabasePoolIdleTimeout:                durationpb.New(time.Minute),
				DatabasePoolMaxLifetime:                durationpb.New(2 * time.Minute),
				DatabaseStartupRetryTimeout:            durationpb.New(10 * time.Second),
				AdminLockAdmissionPermits:              cutil.GetPtr(uint64(8)),
				MaxFindByIds:                           250,
				DenyUnknownFields:                      true,
				InitialObjectsFile:                     cutil.GetPtr("/etc/nico/initial_objects.toml"),
				ShutdownTimeout:                        durationpb.New(30 * time.Second),
				EnableAdminUi:                          true,
				BypassRbac:                             true,
				BgpLeafSessionPassword:                 cutil.GetPtr(corev1.BgpLeafSessionPassword_BGP_LEAF_SESSION_PASSWORD_SITE_WIDE),
				MetricsEndpoint:                        cutil.GetPtr("127.0.0.1:1080"),
				AltMetricPrefix:                        cutil.GetPtr("forge_"),
				PanicOnEarlyTaskReturn:                 true,
				DpuIpmiToolImpl:                        cutil.GetPtr("prod"),
				DpuNetworkMonitorPingerType:            cutil.GetPtr("OobNetBind"),
				BmcSessionLockoutThreshold:             5,
				BmcMaxSessionsPerCaller:                6,
				BmcBackend:                             corev1.BmcBackend_BMC_BACKEND_DRIVERS,
				SshConsoleUrl:                          cutil.GetPtr("https://ssh-console.example.com:8443/"),
				DpuIpmiRebootAttempts:                  cutil.GetPtr(uint32(0)),
				MachineUpdateRunInterval:               cutil.GetPtr(uint64(120)),
				RetainedBootInterfaceWindow:            durationpb.New(30 * 24 * time.Hour),
				MinDpuFunctioningLinks:                 cutil.GetPtr(uint32(0)),
				AllowBmcBasicAuthFallback:              true,
				AllowInsecureDiscovery:                 true,
				ScoutBootInterfaceCorrectionEnabled:    true,
				MaintenanceEndBootConfigRecheckEnabled: true,
				SetHttpBootUriForVendors:               []string{"Dell", "LenovoAMI"},
				X86PxeBootUrlOverride:                  cutil.GetPtr("http://pxe.example.com/x86"),
				ArmPxeBootUrlOverride:                  cutil.GetPtr("http://pxe.example.com/arm"),
				PxePublicBaseUrl:                       "http://pxe.example.com:8080",
				ExternalApiUrl:                         cutil.GetPtr("https://api.example.com:1079"),
				ExternalPxeUrl:                         cutil.GetPtr("http://pxe-external.example.com:8080"),
				ExternalStaticPxeUrl:                   cutil.GetPtr("http://static.example.com:8081"),
				SelectedProfile:                        corev1.BiosProfileType_BIOS_PROFILE_TYPE_POWER_EFFICIENCY,
				IbConfig: &corev1.SiteConfigIbConfig{
					MaxPartitionPerTenant:    8,
					Enabled:                  true,
					AllowInsecure:            true,
					Mtu:                      2,
					RateLimit:                100,
					ServiceLevel:             3,
					FabricMonitorRunInterval: durationpb.New(90 * time.Second),
				},
				IbFabrics: []*corev1.SiteConfigIbFabric{{
					Name:      "default",
					Endpoints: []string{"https://192.0.2.10:443"},
					Pkeys: []*corev1.SiteConfigRange{
						{First: "0x0001", Last: "0x00ff", AutoAssign: true},
						{First: "0x7000", Last: "0x7ffe"},
					},
					Backend:    cutil.GetPtr("local"),
					RemotePool: cutil.GetPtr("ib_fabrics.default.pkey"),
				}},
				Pools: []*corev1.SiteConfigPool{
					{
						Name:              "delegated",
						Type:              corev1.ResourcePoolType_Ipv6Prefix,
						Prefix:            cutil.GetPtr("2001:db8::/48"),
						DelegatePrefixLen: cutil.GetPtr(uint32(64)),
					},
					{
						Name:       "vni",
						Type:       corev1.ResourcePoolType_Integer,
						Ranges:     []*corev1.SiteConfigRange{{First: "1024", Last: "2047", AutoAssign: true}},
						Backend:    cutil.GetPtr("local"),
						RemotePool: cutil.GetPtr("vni"),
					},
				},
				ResourcePoolBackends: []*corev1.SiteConfigResourcePoolBackend{
					{Name: "local", Type: corev1.ResourcePoolBackendKind_RESOURCE_POOL_BACKEND_KIND_INTEGRATED},
					{
						Name:     "remote",
						Type:     corev1.ResourcePoolBackendKind_RESOURCE_POOL_BACKEND_KIND_GRPC,
						Endpoint: cutil.GetPtr("https://allocator.example/"),
						Tls: &corev1.SiteConfigResourcePoolTls{
							CaCertFile: cutil.GetPtr("/etc/nico/allocator-ca.pem"),
						},
					},
				},
				Networks: []*corev1.SiteConfigNetwork{{
					Name:                     "underlay",
					Type:                     corev1.NetworkSegmentType_UNDERLAY,
					Prefix:                   "10.1.0.0/24",
					PrefixV6:                 cutil.GetPtr("2001:db8:1::/64"),
					Gateway:                  cutil.GetPtr("10.1.0.1"),
					Dhcpv6LinkAddress:        cutil.GetPtr("2001:db8:1::1"),
					Mtu:                      1500,
					ReserveFirst:             5,
					AllocationStrategy:       corev1.NetworkAllocationStrategy_NETWORK_ALLOCATION_STRATEGY_RESERVED,
					InferSlaacEui64Addresses: true,
					VpcName:                  cutil.GetPtr("admin"),
				}},
				Vpcs: []*corev1.SiteConfigVpc{{
					Name:                      "admin",
					OrganizationId:            cutil.GetPtr("org-a"),
					NetworkVirtualizationType: corev1.VpcVirtualizationType_FNN,
					RoutingProfileType:        cutil.GetPtr("INTERNAL"),
					RoutingProfileOverrides: &corev1.VpcRoutingProfileOverrides{
						RouteTargetImports:           &corev1.RouteTargets{},
						LeakDefaultRouteFromUnderlay: cutil.GetPtr(true),
						AllowedAnycastPrefixes: &corev1.PrefixFilterPolicyEntries{
							Values: []*corev1.PrefixFilterPolicyEntry{{Prefix: "10.9.0.0/24"}},
						},
					},
					Vni: cutil.GetPtr(int32(4000)),
				}},
				Fnn: &corev1.SiteConfigFnn{
					AdminVpc: &corev1.SiteConfigFnnAdminVpc{
						Enabled:        true,
						L3Only:         true,
						VpcVni:         cutil.GetPtr(uint32(4000)),
						RoutingProfile: &corev1.NamedRoutingProfileConfig{Internal: cutil.GetPtr(true)},
					},
					CommonInternalRouteTarget:    &corev1.RouteTarget{Asn: 65000, Vni: cutil.GetPtr(uint32(100))},
					AdditionalRouteTargetImports: []*corev1.RouteTarget{{Asn: 65001, VniSelf: true}},
					RoutingProfiles: []*corev1.NamedRoutingProfile{{
						Name: "INTERNAL",
						Config: &corev1.NamedRoutingProfileConfig{
							RouteTargetImports: &corev1.RouteTargets{
								Values: []*corev1.RouteTarget{{Asn: 65002, Vni: cutil.GetPtr(uint32(0))}},
							},
							RouteTargetsOnExportsByPrefix: &corev1.PrefixRouteTargets{
								Values: []*corev1.PrefixRouteTarget{{
									Prefix:          "10.8.0.0/16",
									MatchType:       corev1.ExportPrefixMatchType_EXPORT_PREFIX_MATCH_TYPE_LE,
									MaxPrefixLength: cutil.GetPtr(uint32(24)),
									RouteTargets:    []*corev1.RouteTarget{{Asn: 65003, VniSelf: true}},
								}},
							},
							Internal:                    cutil.GetPtr(true),
							TenantPrefixOverlapEligible: true,
							AcceptedLeaksFromUnderlay:   &corev1.PrefixFilterPolicyEntries{},
							AccessTier:                  cutil.GetPtr(uint32(1)),
						},
					}},
					UseVpcVrfLoopback: true,
				},
				NetworkSecurityGroup: &corev1.SiteConfigNetworkSecurityGroup{
					MaxNetworkSecurityGroupSize: 500,
					StatefulAclsEnabled:         true,
					PolicyOverrides: []*corev1.NetworkSecurityGroupRuleAttributes{{
						Id:             cutil.GetPtr("deny-ssh"),
						Direction:      corev1.NetworkSecurityGroupRuleDirection_NSG_RULE_DIRECTION_INGRESS,
						DstPortStart:   cutil.GetPtr(uint32(22)),
						DstPortEnd:     cutil.GetPtr(uint32(22)),
						Protocol:       corev1.NetworkSecurityGroupRuleProtocol_NSG_RULE_PROTO_TCP,
						Action:         corev1.NetworkSecurityGroupRuleAction_NSG_RULE_ACTION_DENY,
						Priority:       10,
						SourceNet:      &corev1.NetworkSecurityGroupRuleAttributes_SrcPrefix{SrcPrefix: "0.0.0.0/0"},
						DestinationNet: &corev1.NetworkSecurityGroupRuleAttributes_DstPrefix{DstPrefix: "10.0.0.0/8"},
					}},
				},
			},
			wantJSON: `{
				"siteId": "0f3a1c4e-9a53-4a8e-b1d2-6f0c2b7d9e11",
				"config": {
					"sitename": "site-a",
					"asn": 65001,
					"dhcpServers": ["10.0.0.2"],
					"routeServers": ["10.0.0.3", "10.0.0.4"],
					"enableRouteServers": true,
					"denyPrefixes": ["192.168.0.0/16"],
					"siteFabricPrefixes": ["10.10.0.0/16", "fd00:10::/48"],
					"maxSitePrefixesPerTenant": 8,
					"vpcIsolationBehavior": "MutualIsolation",
					"initialDomainName": "site-a.example.com",
					"initialDpuAgentUpgradePolicy": "UpOnly",
					"attestationEnabled": true,
					"ntpServers": ["10.0.0.5"],
					"dhcpv6ServerPreference": 0,
					"siteFabricNullRoutes": [],
					"tenantPrefixOverlapEnabled": true,
					"maxSitePrefixIsolationRules": 32,
					"commonTenantHostAsn": 65100,
					"hostNamingStrategy": "SerialNumber",
					"vpcPeeringPolicy": "Exclusive",
					"vpcPeeringPolicyOnExisting": "None",
					"internetL3Vni": 100002,
					"datacenterAsn": 65200,
					"siteGlobalVpcVni": 4000,
					"defaultTenantRoutingProfileType": "INTERNAL",
					"dhcpLeaseExpiryHandling": true,
					"computeAllocationEnforcement": "Always",
					"bmcRotationEnabled": true,
					"uefiRotationEnabled": true,
					"nicLockdownIkmRotationEnabled": true,
					"bmcFactoryResetOnInstanceTerminationEnabled": true,
					"tpmRequired": true,
					"listen": "127.0.0.1:1079",
					"listenOnly": true,
					"listenMode": "PlaintextHttp2",
					"databaseUrl": "postgres://redacted@db.example.com:5432/nico",
					"maxDatabaseConnections": 50,
					"databasePoolAcquireTimeout": 5,
					"databasePoolIdleTimeout": 60,
					"databasePoolMaxLifetime": 120,
					"databaseStartupRetryTimeout": 10,
					"adminLockAdmissionPermits": 8,
					"maxFindByIds": 250,
					"denyUnknownFields": true,
					"initialObjectsFile": "/etc/nico/initial_objects.toml",
					"shutdownTimeout": 30,
					"enableAdminUi": true,
					"bypassRbac": true,
					"bgpLeafSessionPassword": "SiteWide",
					"metricsEndpoint": "127.0.0.1:1080",
					"altMetricPrefix": "forge_",
					"panicOnEarlyTaskReturn": true,
					"dpuIpmiToolImpl": "prod",
					"dpuNetworkMonitorPingerType": "OobNetBind",
					"bmcSessionLockoutThreshold": 5,
					"bmcMaxSessionsPerCaller": 6,
					"bmcBackend": "Drivers",
					"sshConsoleUrl": "https://ssh-console.example.com:8443/",
					"dpuIpmiRebootAttempts": 0,
					"machineUpdateRunInterval": 120,
					"retainedBootInterfaceWindow": 2592000,
					"minDpuFunctioningLinks": 0,
					"allowBmcBasicAuthFallback": true,
					"allowInsecureDiscovery": true,
					"scoutBootInterfaceCorrectionEnabled": true,
					"maintenanceEndBootConfigRecheckEnabled": true,
					"setHttpBootUriForVendors": ["Dell", "LenovoAMI"],
					"x86PxeBootUrlOverride": "http://pxe.example.com/x86",
					"armPxeBootUrlOverride": "http://pxe.example.com/arm",
					"pxePublicBaseUrl": "http://pxe.example.com:8080",
					"externalApiUrl": "https://api.example.com:1079",
					"externalPxeUrl": "http://pxe-external.example.com:8080",
					"externalStaticPxeUrl": "http://static.example.com:8081",
					"selectedProfile": "PowerEfficiency",
					"ibConfig": {
						"maxPartitionPerTenant": 8,
						"enabled": true,
						"allowInsecure": true,
						"mtu": 2,
						"rateLimit": 100,
						"serviceLevel": 3,
						"fabricMonitorRunInterval": 90
					},
					"ibFabrics": [{
						"name": "default",
						"endpoints": ["https://192.0.2.10:443"],
						"pkeys": [
							{"first": "0x0001", "last": "0x00ff", "autoAssign": true},
							{"first": "0x7000", "last": "0x7ffe", "autoAssign": false}
						],
						"backend": "local",
						"remotePool": "ib_fabrics.default.pkey"
					}],
					"pools": [
						{
							"name": "delegated",
							"type": "Ipv6Prefix",
							"ranges": [],
							"prefix": "2001:db8::/48",
							"delegatePrefixLen": 64,
							"backend": null,
							"remotePool": null
						},
						{
							"name": "vni",
							"type": "Integer",
							"ranges": [{"first": "1024", "last": "2047", "autoAssign": true}],
							"prefix": null,
							"delegatePrefixLen": null,
							"backend": "local",
							"remotePool": "vni"
						}
					],
					"resourcePoolBackends": [
						{"name": "local", "type": "Integrated", "endpoint": null, "tls": null},
						{
							"name": "remote",
							"type": "Grpc",
							"endpoint": "https://allocator.example/",
							"tls": {
								"caCertFile": "/etc/nico/allocator-ca.pem",
								"clientCertFile": null,
								"clientKeyFile": null
							}
						}
					],
					"networks": [{
						"name": "underlay",
						"type": "Underlay",
						"prefix": "10.1.0.0/24",
						"prefixV6": "2001:db8:1::/64",
						"gateway": "10.1.0.1",
						"dhcpv6LinkAddress": "2001:db8:1::1",
						"mtu": 1500,
						"reserveFirst": 5,
						"allocationStrategy": "Reserved",
						"inferSlaacEui64Addresses": true,
						"vpcName": "admin"
					}],
					"vpcs": [{
						"name": "admin",
						"organizationId": "org-a",
						"networkVirtualizationType": "FNN",
						"routingProfileType": "INTERNAL",
						"routingProfileOverrides": {
							"routeTargetImports": [],
							"routeTargetsOnExports": null,
							"routeTargetsOnExportsByPrefix": null,
							"leakDefaultRouteFromUnderlay": true,
							"leakTenantHostRoutesToUnderlay": null,
							"tenantLeakCommunitiesAccepted": null,
							"acceptedLeaksFromUnderlay": null,
							"allowedAnycastPrefixes": ["10.9.0.0/24"]
						},
						"vni": 4000
					}],
					"fnn": {
						"adminVpc": {
							"enabled": true,
							"l3Only": true,
							"vpcVni": 4000,
							"routingProfile": {
								"routeTargetImports": null,
								"routeTargetsOnExports": null,
								"routeTargetsOnExportsByPrefix": null,
								"internal": true,
								"tenantPrefixOverlapEligible": false,
								"leakDefaultRouteFromUnderlay": null,
								"leakTenantHostRoutesToUnderlay": null,
								"tenantLeakCommunitiesAccepted": null,
								"acceptedLeaksFromUnderlay": null,
								"allowedAnycastPrefixes": null,
								"accessTier": null
							}
						},
						"commonInternalRouteTarget": {"asn": 65000, "vni": 100, "vniSelf": false},
						"additionalRouteTargetImports": [{"asn": 65001, "vni": null, "vniSelf": true}],
						"routingProfiles": [{
							"name": "INTERNAL",
							"routeTargetImports": [{"asn": 65002, "vni": 0, "vniSelf": false}],
							"routeTargetsOnExports": null,
							"routeTargetsOnExportsByPrefix": [{
								"prefix": "10.8.0.0/16",
								"matchType": "Le",
								"maxPrefixLength": 24,
								"routeTargets": [{"asn": 65003, "vni": null, "vniSelf": true}]
							}],
							"internal": true,
							"tenantPrefixOverlapEligible": true,
							"leakDefaultRouteFromUnderlay": null,
							"leakTenantHostRoutesToUnderlay": null,
							"tenantLeakCommunitiesAccepted": null,
							"acceptedLeaksFromUnderlay": [],
							"allowedAnycastPrefixes": null,
							"accessTier": 1
						}],
						"useVpcVrfLoopback": true
					},
					"networkSecurityGroup": {
						"maxNetworkSecurityGroupSize": 500,
						"statefulAclsEnabled": true,
						"policyOverrides": [{
							"name": "deny-ssh",
							"direction": "INGRESS",
							"sourcePortRange": null,
							"destinationPortRange": "22-22",
							"protocol": "TCP",
							"action": "DENY",
							"priority": 10,
							"sourcePrefix": "0.0.0.0/0",
							"destinationPrefix": "10.0.0.0/8"
						}]
					}
				}
			}`,
		},
		{
			name: "keeps unset values null and empty lists empty",
			siteConfig: &corev1.SiteConfig{
				Asn:                             65001,
				VpcIsolationBehavior:            corev1.VpcIsolationBehaviorType_VPC_ISOLATION_OPEN,
				HostNamingStrategy:              corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_IP_ADDRESS,
				DefaultTenantRoutingProfileType: "EXTERNAL",
				ComputeAllocationEnforcement:    corev1.ComputeAllocationEnforcement_COMPUTE_ALLOCATION_ENFORCEMENT_WARN_ONLY,
				ListenMode:                      corev1.ListenMode_LISTEN_MODE_TLS,
				BmcBackend:                      corev1.BmcBackend_BMC_BACKEND_LIBREDFISH,
				SelectedProfile:                 corev1.BiosProfileType_BIOS_PROFILE_TYPE_PERFORMANCE,
			},
			wantJSON: `{
				"siteId": "0f3a1c4e-9a53-4a8e-b1d2-6f0c2b7d9e11",
				"config": {
					"sitename": null,
					"asn": 65001,
					"dhcpServers": [],
					"routeServers": [],
					"enableRouteServers": false,
					"denyPrefixes": [],
					"siteFabricPrefixes": [],
					"maxSitePrefixesPerTenant": 0,
					"vpcIsolationBehavior": "Open",
					"initialDomainName": null,
					"initialDpuAgentUpgradePolicy": null,
					"attestationEnabled": false,
					"ntpServers": [],
					"dhcpv6ServerPreference": null,
					"siteFabricNullRoutes": null,
					"tenantPrefixOverlapEnabled": false,
					"maxSitePrefixIsolationRules": 0,
					"commonTenantHostAsn": null,
					"hostNamingStrategy": "IpAddress",
					"vpcPeeringPolicy": null,
					"vpcPeeringPolicyOnExisting": null,
					"internetL3Vni": 0,
					"datacenterAsn": 0,
					"siteGlobalVpcVni": null,
					"defaultTenantRoutingProfileType": "EXTERNAL",
					"dhcpLeaseExpiryHandling": false,
					"computeAllocationEnforcement": "WarnOnly",
					"bmcRotationEnabled": false,
					"uefiRotationEnabled": false,
					"nicLockdownIkmRotationEnabled": false,
					"bmcFactoryResetOnInstanceTerminationEnabled": false,
					"tpmRequired": false,
					"listen": "",
					"listenOnly": false,
					"listenMode": "Tls",
					"databaseUrl": "",
					"maxDatabaseConnections": 0,
					"databasePoolAcquireTimeout": 0,
					"databasePoolIdleTimeout": 0,
					"databasePoolMaxLifetime": 0,
					"databaseStartupRetryTimeout": 0,
					"adminLockAdmissionPermits": null,
					"maxFindByIds": 0,
					"denyUnknownFields": false,
					"initialObjectsFile": null,
					"shutdownTimeout": 0,
					"enableAdminUi": false,
					"bypassRbac": false,
					"bgpLeafSessionPassword": null,
					"metricsEndpoint": null,
					"altMetricPrefix": null,
					"panicOnEarlyTaskReturn": false,
					"dpuIpmiToolImpl": null,
					"dpuNetworkMonitorPingerType": null,
					"bmcSessionLockoutThreshold": 0,
					"bmcMaxSessionsPerCaller": 0,
					"bmcBackend": "Libredfish",
					"sshConsoleUrl": null,
					"dpuIpmiRebootAttempts": null,
					"machineUpdateRunInterval": null,
					"retainedBootInterfaceWindow": null,
					"minDpuFunctioningLinks": null,
					"allowBmcBasicAuthFallback": false,
					"allowInsecureDiscovery": false,
					"scoutBootInterfaceCorrectionEnabled": false,
					"maintenanceEndBootConfigRecheckEnabled": false,
					"setHttpBootUriForVendors": [],
					"x86PxeBootUrlOverride": null,
					"armPxeBootUrlOverride": null,
					"pxePublicBaseUrl": "",
					"externalApiUrl": null,
					"externalPxeUrl": null,
					"externalStaticPxeUrl": null,
					"selectedProfile": "Performance",
					"ibConfig": null,
					"ibFabrics": [],
					"pools": [],
					"resourcePoolBackends": [],
					"networks": [],
					"vpcs": [],
					"fnn": null,
					"networkSecurityGroup": {
						"maxNetworkSecurityGroupSize": 0,
						"statefulAclsEnabled": false,
						"policyOverrides": []
					}
				}
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(NewAPISiteConfig(siteID, tt.siteConfig))
			require.NoError(t, err)
			assert.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

// A set policy of Off is the zero enum value, so it must not be confused with
// a policy the config leaves unset.
func TestNewAPISiteConfig_ReportsExplicitOffUpgradePolicy(t *testing.T) {
	got := NewAPISiteConfig("0f3a1c4e-9a53-4a8e-b1d2-6f0c2b7d9e11", &corev1.SiteConfig{
		InitialDpuAgentUpgradePolicy: cutil.GetPtr(corev1.AgentUpgradePolicy_OFF),
	})

	require.NotNil(t, got.Config.InitialDpuAgentUpgradePolicy)
	assert.Equal(t, SiteConfigDpuAgentUpgradePolicyOff, *got.Config.InitialDpuAgentUpgradePolicy)
}
