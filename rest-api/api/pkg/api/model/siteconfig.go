// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package model

import (
	corev1 "github.com/NVIDIA/infra-controller/rest-api/proto/core/gen/v1"
)

const (
	// SiteConfigVpcIsolationBehaviorMutualIsolation isolates VPCs from each other
	SiteConfigVpcIsolationBehaviorMutualIsolation = "MutualIsolation"
	// SiteConfigVpcIsolationBehaviorOpen applies no isolation between VPCs
	SiteConfigVpcIsolationBehaviorOpen = "Open"

	// SiteConfigDpuAgentUpgradePolicyOff never upgrades the DPU agent
	SiteConfigDpuAgentUpgradePolicyOff = "Off"
	// SiteConfigDpuAgentUpgradePolicyUpOnly upgrades the DPU agent but never downgrades it
	SiteConfigDpuAgentUpgradePolicyUpOnly = "UpOnly"
	// SiteConfigDpuAgentUpgradePolicyUpDown upgrades or downgrades the DPU agent to match Core
	SiteConfigDpuAgentUpgradePolicyUpDown = "UpDown"

	// SiteConfigHostNamingStrategyIPAddress derives a hostname from the interface's IP address
	SiteConfigHostNamingStrategyIPAddress = "IpAddress"
	// SiteConfigHostNamingStrategySerialNumber derives a hostname from the Machine's serial number
	SiteConfigHostNamingStrategySerialNumber = "SerialNumber"
	// SiteConfigHostNamingStrategyMacAddress derives a hostname from each interface's MAC address
	SiteConfigHostNamingStrategyMacAddress = "MacAddress"
	// SiteConfigHostNamingStrategyFun assigns a stable adjective-noun hostname
	SiteConfigHostNamingStrategyFun = "Fun"

	// SiteConfigVpcPeeringPolicyExclusive allows peering only between VPCs with compatible network virtualization
	SiteConfigVpcPeeringPolicyExclusive = "Exclusive"
	// SiteConfigVpcPeeringPolicyMixed is a deprecated value that behaves as Exclusive
	SiteConfigVpcPeeringPolicyMixed = "Mixed"
	// SiteConfigVpcPeeringPolicyNone does not allow VPC peering
	SiteConfigVpcPeeringPolicyNone = "None"

	// SiteConfigComputeAllocationEnforcementWarnOnly never rejects an Instance request and logs what enforcement would do
	SiteConfigComputeAllocationEnforcementWarnOnly = "WarnOnly"
	// SiteConfigComputeAllocationEnforcementEnforceIfPresent enforces only for a Tenant that has Allocations
	SiteConfigComputeAllocationEnforcementEnforceIfPresent = "EnforceIfPresent"
	// SiteConfigComputeAllocationEnforcementAlways rejects an Instance request from a Tenant without Allocations
	SiteConfigComputeAllocationEnforcementAlways = "Always"

	// SiteConfigListenModePlaintextHTTP1 serves the Core gRPC API over plaintext HTTP/1.1
	SiteConfigListenModePlaintextHTTP1 = "PlaintextHttp1"
	// SiteConfigListenModePlaintextHTTP2 serves the Core gRPC API over plaintext HTTP/2
	SiteConfigListenModePlaintextHTTP2 = "PlaintextHttp2"
	// SiteConfigListenModeTLS serves the Core gRPC API over TLS
	SiteConfigListenModeTLS = "Tls"

	// SiteConfigBgpLeafSessionPasswordSiteWide uses one Site-wide password from the credentials store
	SiteConfigBgpLeafSessionPasswordSiteWide = "SiteWide"

	// SiteConfigBmcBackendLibredfish runs BMC operations through libredfish clients
	SiteConfigBmcBackendLibredfish = "Libredfish"
	// SiteConfigBmcBackendDrivers runs BMC operations through the drivers selected for each BMC
	SiteConfigBmcBackendDrivers = "Drivers"

	// SiteConfigSelectedProfilePerformance applies the Performance BIOS profile
	SiteConfigSelectedProfilePerformance = "Performance"
	// SiteConfigSelectedProfilePowerEfficiency applies the PowerEfficiency BIOS profile
	SiteConfigSelectedProfilePowerEfficiency = "PowerEfficiency"
)

// APISiteConfig is the site config of NICo Core on a Site: the config Core
// loaded when it started, with secrets removed. It is read-only: a value
// changes only through the config files and a Core restart.
type APISiteConfig struct {
	// SiteID is the ID of the Site the config belongs to
	SiteID string `json:"siteId"`
	// Config holds the site config values Core reports
	Config APISiteConfigValues `json:"config"`
}

// APISiteConfigValues mirrors the top-level site config keys Core reports,
// in camelCase. A duration is in whole seconds.
type APISiteConfigValues struct {
	// Sitename is the human-readable name of the Site, nil when not set
	Sitename *string `json:"sitename"`
	// Asn is the Autonomous System Number DPUs use for BGP routing
	Asn uint32 `json:"asn"`
	// DhcpServers are the DHCP server addresses announced to DPUs
	DhcpServers []string `json:"dhcpServers"`
	// RouteServers are the route server addresses for L2VPN support
	RouteServers []string `json:"routeServers"`
	// EnableRouteServers reports whether route servers are added to DPU routing configs
	EnableRouteServers bool `json:"enableRouteServers"`
	// DenyPrefixes are the prefixes Tenant Instances are blocked from reaching
	DenyPrefixes []string `json:"denyPrefixes"`
	// SiteFabricPrefixes are the prefixes assigned for Tenant use within the Site
	SiteFabricPrefixes []string `json:"siteFabricPrefixes"`
	// MaxSitePrefixesPerTenant is the maximum number of Tenant-managed Site prefixes kept for one Tenant
	MaxSitePrefixesPerTenant uint32 `json:"maxSitePrefixesPerTenant"`
	// VpcIsolationBehavior is the VPC isolation policy, MutualIsolation or Open
	VpcIsolationBehavior string `json:"vpcIsolationBehavior"`
	// InitialDomainName is the domain Core creates when none exists, nil when not set
	InitialDomainName *string `json:"initialDomainName"`
	// InitialDpuAgentUpgradePolicy is the DPU agent upgrade policy Core stores at startup, nil when not set
	InitialDpuAgentUpgradePolicy *string `json:"initialDpuAgentUpgradePolicy"`
	// AttestationEnabled reports whether TPM-based Machine attestation is enabled
	AttestationEnabled bool `json:"attestationEnabled"`
	// NtpServers are the NTP server addresses used for BMC time configuration and announced through DHCP
	NtpServers []string `json:"ntpServers"`
	// Dhcpv6ServerPreference is the DHCPv6 Preference value DPU DHCP servers advertise, nil when not set
	Dhcpv6ServerPreference *uint32 `json:"dhcpv6ServerPreference"`
	// SiteFabricNullRoutes are the blackhole route prefixes the site config declares, nil when the key is not set
	SiteFabricNullRoutes []string `json:"siteFabricNullRoutes"`
	// TenantPrefixOverlapEnabled reports whether Tenant prefix overlap checks are enabled
	TenantPrefixOverlapEnabled bool `json:"tenantPrefixOverlapEnabled"`
	// MaxSitePrefixIsolationRules is the maximum compacted DPU Site prefix input admitted for a new Tenant root
	MaxSitePrefixIsolationRules uint32 `json:"maxSitePrefixIsolationRules"`
	// CommonTenantHostAsn is the ASN Tenants use to peer with the DPU, nil when not set
	CommonTenantHostAsn *uint32 `json:"commonTenantHostAsn"`
	// HostNamingStrategy is how new Machine hostnames are derived
	HostNamingStrategy string `json:"hostNamingStrategy"`
	// VpcPeeringPolicy is the VPC peering creation policy, nil when not set
	VpcPeeringPolicy *string `json:"vpcPeeringPolicy"`
	// VpcPeeringPolicyOnExisting is the activation policy for stored VPC peerings, nil when not set
	VpcPeeringPolicyOnExisting *string `json:"vpcPeeringPolicyOnExisting"`
	// InternetL3Vni is the L3 VNI for FNN VPC Internet connectivity
	InternetL3Vni uint32 `json:"internetL3Vni"`
	// DatacenterAsn is the datacenter ASN FNN uses for route targets
	DatacenterAsn uint32 `json:"datacenterAsn"`
	// SiteGlobalVpcVni is the VNI every VRF shares, nil when not set
	SiteGlobalVpcVni *uint32 `json:"siteGlobalVpcVni"`
	// DefaultTenantRoutingProfileType is the routing profile assigned to a Tenant when it is created
	DefaultTenantRoutingProfileType string `json:"defaultTenantRoutingProfileType"`
	// DhcpLeaseExpiryHandling reports whether Core releases an IP address when its DHCP lease expires
	DhcpLeaseExpiryHandling bool `json:"dhcpLeaseExpiryHandling"`
	// ComputeAllocationEnforcement is how compute Allocations are enforced on new Instance requests
	ComputeAllocationEnforcement string `json:"computeAllocationEnforcement"`
	// BmcRotationEnabled reports whether a Ready host rotates its BMC credentials without being forced
	BmcRotationEnabled bool `json:"bmcRotationEnabled"`
	// UefiRotationEnabled reports whether a Ready host rotates its UEFI credentials without being forced
	UefiRotationEnabled bool `json:"uefiRotationEnabled"`
	// NicLockdownIkmRotationEnabled reports whether SuperNIC lockdown keys migrate to a staged IKM version
	NicLockdownIkmRotationEnabled bool `json:"nicLockdownIkmRotationEnabled"`
	// BmcFactoryResetOnInstanceTerminationEnabled reports whether Tenant release factory-resets the host BMC
	BmcFactoryResetOnInstanceTerminationEnabled bool `json:"bmcFactoryResetOnInstanceTerminationEnabled"`
	// TpmRequired reports whether Machine registration requires a TPM module
	TpmRequired bool `json:"tpmRequired"`
	// Listen is the socket address the Core gRPC API server listens on
	Listen string `json:"listen"`
	// ListenOnly reports whether Core only serves connections and runs no background services
	ListenOnly bool `json:"listenOnly"`
	// ListenMode is the transport mode of the Core gRPC API server
	ListenMode string `json:"listenMode"`
	// DatabaseURL is the Postgres connection string with the user name and password removed
	DatabaseURL string `json:"databaseUrl"`
	// MaxDatabaseConnections is the maximum size of the database connection pool
	MaxDatabaseConnections uint32 `json:"maxDatabaseConnections"`
	// DatabasePoolAcquireTimeout is how long a caller may wait for a pooled database connection, in seconds
	DatabasePoolAcquireTimeout int64 `json:"databasePoolAcquireTimeout"`
	// DatabasePoolIdleTimeout is how long a pooled database connection may sit unused, in seconds
	DatabasePoolIdleTimeout int64 `json:"databasePoolIdleTimeout"`
	// DatabasePoolMaxLifetime is the maximum age of a pooled database connection, in seconds
	DatabasePoolMaxLifetime int64 `json:"databasePoolMaxLifetime"`
	// DatabaseStartupRetryTimeout is how long Core retries the first database connection at startup, in seconds
	DatabaseStartupRetryTimeout int64 `json:"databaseStartupRetryTimeout"`
	// AdminLockAdmissionPermits is the number of permits in front of the admin-segment advisory locks, nil when not set
	AdminLockAdmissionPermits *uint64 `json:"adminLockAdmissionPermits"`
	// MaxFindByIDs is the maximum number of IDs or names one find-by-IDs style request accepts
	MaxFindByIDs uint32 `json:"maxFindByIds"`
	// DenyUnknownFields reports whether an unknown config field prevents startup
	DenyUnknownFields bool `json:"denyUnknownFields"`
	// InitialObjectsFile is the path of the file that seeds the database, nil when not set
	InitialObjectsFile *string `json:"initialObjectsFile"`
	// ShutdownTimeout is how long Core waits for a graceful shutdown, in seconds
	ShutdownTimeout int64 `json:"shutdownTimeout"`
	// EnableAdminUI reports whether Core serves the admin web UI
	EnableAdminUI bool `json:"enableAdminUi"`
	// BypassRbac reports whether role-based access control enforcement is disabled in Core
	BypassRbac bool `json:"bypassRbac"`
	// BgpLeafSessionPassword is the password source for leaf ToR BGP sessions, nil when not set
	BgpLeafSessionPassword *string `json:"bgpLeafSessionPassword"`
	// MetricsEndpoint is the socket address that serves Prometheus metrics, nil when not set
	MetricsEndpoint *string `json:"metricsEndpoint"`
	// AltMetricPrefix is the alternative metric prefix emitted alongside the default one, nil when not set
	AltMetricPrefix *string `json:"altMetricPrefix"`
	// PanicOnEarlyTaskReturn reports whether Core panics when a background task finishes before shutdown
	PanicOnEarlyTaskReturn bool `json:"panicOnEarlyTaskReturn"`
	// DpuIpmiToolImpl is the IPMI tool implementation for DPU power control, nil when not set
	DpuIpmiToolImpl *string `json:"dpuIpmiToolImpl"`
	// DpuNetworkMonitorPingerType is the pinger the DPU network monitor uses, nil when not set
	DpuNetworkMonitorPingerType *string `json:"dpuNetworkMonitorPingerType"`
	// BmcSessionLockoutThreshold is the number of consecutive BMC login failures after which Core stops trying
	BmcSessionLockoutThreshold uint32 `json:"bmcSessionLockoutThreshold"`
	// BmcMaxSessionsPerCaller is the maximum number of outstanding Redfish sessions per calling service on one BMC
	BmcMaxSessionsPerCaller uint64 `json:"bmcMaxSessionsPerCaller"`
	// BmcBackend is the client BMC operations run through
	BmcBackend string `json:"bmcBackend"`
	// SSHConsoleURL is the endpoint of the SSH console service, nil when not set
	SSHConsoleURL *string `json:"sshConsoleUrl"`
	// DpuIpmiRebootAttempts is the number of attempts per IPMI command, nil when not set
	DpuIpmiRebootAttempts *uint32 `json:"dpuIpmiRebootAttempts"`
	// MachineUpdateRunInterval is the interval at which Core checks for Machine updates, in seconds, nil when not set
	MachineUpdateRunInterval *uint64 `json:"machineUpdateRunInterval"`
	// RetainedBootInterfaceWindow is how long a retained boot interface pair stays applicable, in seconds, nil when not set
	RetainedBootInterfaceWindow *int64 `json:"retainedBootInterfaceWindow"`
	// MinDpuFunctioningLinks is the minimum number of established DPU ToR BGP links, nil when not set
	MinDpuFunctioningLinks *uint32 `json:"minDpuFunctioningLinks"`
	// AllowBmcBasicAuthFallback reports whether Core may return a user name and password for a BMC without a session service
	AllowBmcBasicAuthFallback bool `json:"allowBmcBasicAuthFallback"`
	// AllowInsecureDiscovery reports whether Machine discovery trusts the interface ID the caller supplies
	AllowInsecureDiscovery bool `json:"allowInsecureDiscovery"`
	// ScoutBootInterfaceCorrectionEnabled reports whether Core may correct a recorded boot interface selection
	ScoutBootInterfaceCorrectionEnabled bool `json:"scoutBootInterfaceCorrectionEnabled"`
	// MaintenanceEndBootConfigRecheckEnabled is the value of the key of the same name
	MaintenanceEndBootConfigRecheckEnabled bool `json:"maintenanceEndBootConfigRecheckEnabled"`
	// SetHTTPBootURIForVendors are the BMC vendors for which Core pins the UEFI HTTP boot URL on the BMC
	SetHTTPBootURIForVendors []string `json:"setHttpBootUriForVendors"`
	// X86PxeBootURLOverride overrides the PXE boot URL on x86 Machines, nil when not set
	X86PxeBootURLOverride *string `json:"x86PxeBootUrlOverride"`
	// ArmPxeBootURLOverride overrides the PXE boot URL on ARM Machines, nil when not set
	ArmPxeBootURLOverride *string `json:"armPxeBootUrlOverride"`
	// PxePublicBaseURL is the canonical PXE base URL
	PxePublicBaseURL string `json:"pxePublicBaseUrl"`
	// ExternalAPIURL is the API URL handed to hosts on the static-assignments segment, nil when not set
	ExternalAPIURL *string `json:"externalApiUrl"`
	// ExternalPxeURL is the PXE URL handed to hosts on the static-assignments segment, nil when not set
	ExternalPxeURL *string `json:"externalPxeUrl"`
	// ExternalStaticPxeURL is the static PXE URL handed to hosts on the static-assignments segment, nil when not set
	ExternalStaticPxeURL *string `json:"externalStaticPxeUrl"`
	// SelectedProfile is the BIOS profile type applied to a Machine without a per-model override
	SelectedProfile string `json:"selectedProfile"`
	// IbConfig holds the InfiniBand fabric management settings, nil when the config has none
	IbConfig *APISiteConfigIbConfig `json:"ibConfig"`
	// IbFabrics are the declared InfiniBand fabrics, sorted by name
	IbFabrics []APISiteConfigIbFabric `json:"ibFabrics"`
	// Pools are the declared resource pools, sorted by name
	Pools []APISiteConfigPool `json:"pools"`
	// ResourcePoolBackends are the named resource pool backends, sorted by name
	ResourcePoolBackends []APISiteConfigResourcePoolBackend `json:"resourcePoolBackends"`
	// Networks are the network segments declared for creation at startup, sorted by name
	Networks []APISiteConfigNetwork `json:"networks"`
	// Vpcs are the VPCs declared for creation at startup, sorted by name
	Vpcs []APISiteConfigVpc `json:"vpcs"`
	// Fnn holds the Fabric Nearest Neighbor settings, nil when the config has none
	Fnn *APISiteConfigFnn `json:"fnn"`
	// NetworkSecurityGroup holds the Network Security Group settings
	NetworkSecurityGroup APISiteConfigNetworkSecurityGroup `json:"networkSecurityGroup"`
}

// NewAPISiteConfig maps the SiteConfig reported by a Site's Core onto the REST
// model. A list Core reports as empty stays an empty list, never null.
func NewAPISiteConfig(siteID string, siteConfig *corev1.SiteConfig) *APISiteConfig {
	var initialDpuAgentUpgradePolicy *string
	if siteConfig.InitialDpuAgentUpgradePolicy != nil {
		policy := siteConfigDpuAgentUpgradePolicyFromProto(siteConfig.GetInitialDpuAgentUpgradePolicy())
		initialDpuAgentUpgradePolicy = &policy
	}

	// A nil list means the config does not set the key. A declared list
	// stays a list even when it is empty.
	var siteFabricNullRoutes []string
	if siteConfig.GetSiteFabricNullRoutes() != nil {
		siteFabricNullRoutes = append([]string{}, siteConfig.GetSiteFabricNullRoutes().GetItems()...)
	}

	var vpcPeeringPolicy *string
	if siteConfig.VpcPeeringPolicy != nil {
		policy := siteConfigVpcPeeringPolicyFromProto(siteConfig.GetVpcPeeringPolicy())
		vpcPeeringPolicy = &policy
	}

	var vpcPeeringPolicyOnExisting *string
	if siteConfig.VpcPeeringPolicyOnExisting != nil {
		policy := siteConfigVpcPeeringPolicyFromProto(siteConfig.GetVpcPeeringPolicyOnExisting())
		vpcPeeringPolicyOnExisting = &policy
	}

	var bgpLeafSessionPassword *string
	if siteConfig.BgpLeafSessionPassword != nil {
		source := siteConfigBgpLeafSessionPasswordFromProto(siteConfig.GetBgpLeafSessionPassword())
		bgpLeafSessionPassword = &source
	}

	var retainedBootInterfaceWindow *int64
	if siteConfig.RetainedBootInterfaceWindow != nil {
		seconds := siteConfig.GetRetainedBootInterfaceWindow().GetSeconds()
		retainedBootInterfaceWindow = &seconds
	}

	return &APISiteConfig{
		SiteID: siteID,
		Config: APISiteConfigValues{
			Sitename:                        siteConfig.Sitename,
			Asn:                             siteConfig.GetAsn(),
			DhcpServers:                     append([]string{}, siteConfig.GetDhcpServers()...),
			RouteServers:                    append([]string{}, siteConfig.GetRouteServers()...),
			EnableRouteServers:              siteConfig.GetEnableRouteServers(),
			DenyPrefixes:                    append([]string{}, siteConfig.GetDenyPrefixes()...),
			SiteFabricPrefixes:              append([]string{}, siteConfig.GetSiteFabricPrefixes()...),
			MaxSitePrefixesPerTenant:        siteConfig.GetMaxSitePrefixesPerTenant(),
			VpcIsolationBehavior:            siteConfigVpcIsolationBehaviorFromProto(siteConfig.GetVpcIsolationBehavior()),
			InitialDomainName:               siteConfig.InitialDomainName,
			InitialDpuAgentUpgradePolicy:    initialDpuAgentUpgradePolicy,
			AttestationEnabled:              siteConfig.GetAttestationEnabled(),
			NtpServers:                      append([]string{}, siteConfig.GetNtpServers()...),
			Dhcpv6ServerPreference:          siteConfig.Dhcpv6ServerPreference,
			SiteFabricNullRoutes:            siteFabricNullRoutes,
			TenantPrefixOverlapEnabled:      siteConfig.GetTenantPrefixOverlapEnabled(),
			MaxSitePrefixIsolationRules:     siteConfig.GetMaxSitePrefixIsolationRules(),
			CommonTenantHostAsn:             siteConfig.CommonTenantHostAsn,
			HostNamingStrategy:              siteConfigHostNamingStrategyFromProto(siteConfig.GetHostNamingStrategy()),
			VpcPeeringPolicy:                vpcPeeringPolicy,
			VpcPeeringPolicyOnExisting:      vpcPeeringPolicyOnExisting,
			InternetL3Vni:                   siteConfig.GetInternetL3Vni(),
			DatacenterAsn:                   siteConfig.GetDatacenterAsn(),
			SiteGlobalVpcVni:                siteConfig.SiteGlobalVpcVni,
			DefaultTenantRoutingProfileType: siteConfig.GetDefaultTenantRoutingProfileType(),
			DhcpLeaseExpiryHandling:         siteConfig.GetDhcpLeaseExpiryHandling(),
			ComputeAllocationEnforcement:    siteConfigComputeAllocationEnforcementFromProto(siteConfig.GetComputeAllocationEnforcement()),
			BmcRotationEnabled:              siteConfig.GetBmcRotationEnabled(),
			UefiRotationEnabled:             siteConfig.GetUefiRotationEnabled(),
			NicLockdownIkmRotationEnabled:   siteConfig.GetNicLockdownIkmRotationEnabled(),
			BmcFactoryResetOnInstanceTerminationEnabled: siteConfig.GetBmcFactoryResetOnInstanceTerminationEnabled(),
			TpmRequired:                            siteConfig.GetTpmRequired(),
			Listen:                                 siteConfig.GetListen(),
			ListenOnly:                             siteConfig.GetListenOnly(),
			ListenMode:                             siteConfigListenModeFromProto(siteConfig.GetListenMode()),
			DatabaseURL:                            siteConfig.GetDatabaseUrl(),
			MaxDatabaseConnections:                 siteConfig.GetMaxDatabaseConnections(),
			DatabasePoolAcquireTimeout:             siteConfig.GetDatabasePoolAcquireTimeout().GetSeconds(),
			DatabasePoolIdleTimeout:                siteConfig.GetDatabasePoolIdleTimeout().GetSeconds(),
			DatabasePoolMaxLifetime:                siteConfig.GetDatabasePoolMaxLifetime().GetSeconds(),
			DatabaseStartupRetryTimeout:            siteConfig.GetDatabaseStartupRetryTimeout().GetSeconds(),
			AdminLockAdmissionPermits:              siteConfig.AdminLockAdmissionPermits,
			MaxFindByIDs:                           siteConfig.GetMaxFindByIds(),
			DenyUnknownFields:                      siteConfig.GetDenyUnknownFields(),
			InitialObjectsFile:                     siteConfig.InitialObjectsFile,
			ShutdownTimeout:                        siteConfig.GetShutdownTimeout().GetSeconds(),
			EnableAdminUI:                          siteConfig.GetEnableAdminUi(),
			BypassRbac:                             siteConfig.GetBypassRbac(),
			BgpLeafSessionPassword:                 bgpLeafSessionPassword,
			MetricsEndpoint:                        siteConfig.MetricsEndpoint,
			AltMetricPrefix:                        siteConfig.AltMetricPrefix,
			PanicOnEarlyTaskReturn:                 siteConfig.GetPanicOnEarlyTaskReturn(),
			DpuIpmiToolImpl:                        siteConfig.DpuIpmiToolImpl,
			DpuNetworkMonitorPingerType:            siteConfig.DpuNetworkMonitorPingerType,
			BmcSessionLockoutThreshold:             siteConfig.GetBmcSessionLockoutThreshold(),
			BmcMaxSessionsPerCaller:                siteConfig.GetBmcMaxSessionsPerCaller(),
			BmcBackend:                             siteConfigBmcBackendFromProto(siteConfig.GetBmcBackend()),
			SSHConsoleURL:                          siteConfig.SshConsoleUrl,
			DpuIpmiRebootAttempts:                  siteConfig.DpuIpmiRebootAttempts,
			MachineUpdateRunInterval:               siteConfig.MachineUpdateRunInterval,
			RetainedBootInterfaceWindow:            retainedBootInterfaceWindow,
			MinDpuFunctioningLinks:                 siteConfig.MinDpuFunctioningLinks,
			AllowBmcBasicAuthFallback:              siteConfig.GetAllowBmcBasicAuthFallback(),
			AllowInsecureDiscovery:                 siteConfig.GetAllowInsecureDiscovery(),
			ScoutBootInterfaceCorrectionEnabled:    siteConfig.GetScoutBootInterfaceCorrectionEnabled(),
			MaintenanceEndBootConfigRecheckEnabled: siteConfig.GetMaintenanceEndBootConfigRecheckEnabled(),
			SetHTTPBootURIForVendors:               append([]string{}, siteConfig.GetSetHttpBootUriForVendors()...),
			X86PxeBootURLOverride:                  siteConfig.X86PxeBootUrlOverride,
			ArmPxeBootURLOverride:                  siteConfig.ArmPxeBootUrlOverride,
			PxePublicBaseURL:                       siteConfig.GetPxePublicBaseUrl(),
			ExternalAPIURL:                         siteConfig.ExternalApiUrl,
			ExternalPxeURL:                         siteConfig.ExternalPxeUrl,
			ExternalStaticPxeURL:                   siteConfig.ExternalStaticPxeUrl,
			SelectedProfile:                        siteConfigSelectedProfileFromProto(siteConfig.GetSelectedProfile()),
			IbConfig:                               newAPISiteConfigIbConfig(siteConfig.GetIbConfig()),
			IbFabrics:                              newAPISiteConfigIbFabrics(siteConfig.GetIbFabrics()),
			Pools:                                  newAPISiteConfigPools(siteConfig.GetPools()),
			ResourcePoolBackends:                   newAPISiteConfigResourcePoolBackends(siteConfig.GetResourcePoolBackends()),
			Networks:                               newAPISiteConfigNetworks(siteConfig.GetNetworks()),
			Vpcs:                                   newAPISiteConfigVpcs(siteConfig.GetVpcs()),
			Fnn:                                    newAPISiteConfigFnn(siteConfig.GetFnn()),
			NetworkSecurityGroup:                   newAPISiteConfigNetworkSecurityGroup(siteConfig.GetNetworkSecurityGroup()),
		},
	}
}

// siteConfigVpcIsolationBehaviorFromProto returns the REST name of a VPC
// isolation policy. A value this REST version does not know is returned under
// its Core name, so a newer Core never has its policy reported as another one.
func siteConfigVpcIsolationBehaviorFromProto(behavior corev1.VpcIsolationBehaviorType) string {
	switch behavior {
	case corev1.VpcIsolationBehaviorType_VPC_ISOLATION_MUTUAL:
		return SiteConfigVpcIsolationBehaviorMutualIsolation
	case corev1.VpcIsolationBehaviorType_VPC_ISOLATION_OPEN:
		return SiteConfigVpcIsolationBehaviorOpen
	default:
		return behavior.String()
	}
}

// siteConfigDpuAgentUpgradePolicyFromProto returns the REST name of a DPU
// agent upgrade policy. An unknown value is returned under its Core name.
func siteConfigDpuAgentUpgradePolicyFromProto(policy corev1.AgentUpgradePolicy) string {
	switch policy {
	case corev1.AgentUpgradePolicy_OFF:
		return SiteConfigDpuAgentUpgradePolicyOff
	case corev1.AgentUpgradePolicy_UP_ONLY:
		return SiteConfigDpuAgentUpgradePolicyUpOnly
	case corev1.AgentUpgradePolicy_UP_DOWN:
		return SiteConfigDpuAgentUpgradePolicyUpDown
	default:
		return policy.String()
	}
}

// siteConfigHostNamingStrategyFromProto returns the REST name of a host naming
// strategy. An unknown value is returned under its Core name.
func siteConfigHostNamingStrategyFromProto(strategy corev1.HostNamingStrategy) string {
	switch strategy {
	case corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_IP_ADDRESS:
		return SiteConfigHostNamingStrategyIPAddress
	case corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_SERIAL_NUMBER:
		return SiteConfigHostNamingStrategySerialNumber
	case corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_MAC_ADDRESS:
		return SiteConfigHostNamingStrategyMacAddress
	case corev1.HostNamingStrategy_HOST_NAMING_STRATEGY_FUN:
		return SiteConfigHostNamingStrategyFun
	default:
		return strategy.String()
	}
}

// siteConfigVpcPeeringPolicyFromProto returns the REST name of a VPC peering
// policy. An unknown value is returned under its Core name.
func siteConfigVpcPeeringPolicyFromProto(policy corev1.VpcPeeringPolicy) string {
	switch policy {
	case corev1.VpcPeeringPolicy_VPC_PEERING_POLICY_EXCLUSIVE:
		return SiteConfigVpcPeeringPolicyExclusive
	case corev1.VpcPeeringPolicy_VPC_PEERING_POLICY_MIXED:
		return SiteConfigVpcPeeringPolicyMixed
	case corev1.VpcPeeringPolicy_VPC_PEERING_POLICY_NONE:
		return SiteConfigVpcPeeringPolicyNone
	default:
		return policy.String()
	}
}

// siteConfigComputeAllocationEnforcementFromProto returns the REST name of a
// compute Allocation enforcement mode. An unknown value is returned under its
// Core name.
func siteConfigComputeAllocationEnforcementFromProto(enforcement corev1.ComputeAllocationEnforcement) string {
	switch enforcement {
	case corev1.ComputeAllocationEnforcement_COMPUTE_ALLOCATION_ENFORCEMENT_WARN_ONLY:
		return SiteConfigComputeAllocationEnforcementWarnOnly
	case corev1.ComputeAllocationEnforcement_COMPUTE_ALLOCATION_ENFORCEMENT_ENFORCE_IF_PRESENT:
		return SiteConfigComputeAllocationEnforcementEnforceIfPresent
	case corev1.ComputeAllocationEnforcement_COMPUTE_ALLOCATION_ENFORCEMENT_ALWAYS:
		return SiteConfigComputeAllocationEnforcementAlways
	default:
		return enforcement.String()
	}
}

// siteConfigListenModeFromProto returns the REST name of a listen mode. An
// unknown value is returned under its Core name.
func siteConfigListenModeFromProto(mode corev1.ListenMode) string {
	switch mode {
	case corev1.ListenMode_LISTEN_MODE_PLAINTEXT_HTTP1:
		return SiteConfigListenModePlaintextHTTP1
	case corev1.ListenMode_LISTEN_MODE_PLAINTEXT_HTTP2:
		return SiteConfigListenModePlaintextHTTP2
	case corev1.ListenMode_LISTEN_MODE_TLS:
		return SiteConfigListenModeTLS
	default:
		return mode.String()
	}
}

// siteConfigBgpLeafSessionPasswordFromProto returns the REST name of a leaf
// BGP session password source. An unknown value is returned under its Core
// name.
func siteConfigBgpLeafSessionPasswordFromProto(source corev1.BgpLeafSessionPassword) string {
	switch source {
	case corev1.BgpLeafSessionPassword_BGP_LEAF_SESSION_PASSWORD_SITE_WIDE:
		return SiteConfigBgpLeafSessionPasswordSiteWide
	default:
		return source.String()
	}
}

// siteConfigBmcBackendFromProto returns the REST name of a BMC backend. An
// unknown value is returned under its Core name.
func siteConfigBmcBackendFromProto(backend corev1.BmcBackend) string {
	switch backend {
	case corev1.BmcBackend_BMC_BACKEND_LIBREDFISH:
		return SiteConfigBmcBackendLibredfish
	case corev1.BmcBackend_BMC_BACKEND_DRIVERS:
		return SiteConfigBmcBackendDrivers
	default:
		return backend.String()
	}
}

// siteConfigSelectedProfileFromProto returns the REST name of a BIOS profile
// type. An unknown value is returned under its Core name.
func siteConfigSelectedProfileFromProto(profile corev1.BiosProfileType) string {
	switch profile {
	case corev1.BiosProfileType_BIOS_PROFILE_TYPE_PERFORMANCE:
		return SiteConfigSelectedProfilePerformance
	case corev1.BiosProfileType_BIOS_PROFILE_TYPE_POWER_EFFICIENCY:
		return SiteConfigSelectedProfilePowerEfficiency
	default:
		return profile.String()
	}
}
