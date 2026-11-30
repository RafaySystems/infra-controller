// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package model

import (
	corev1 "github.com/NVIDIA/infra-controller/rest-api/proto/core/gen/v1"
)

const (
	// SiteConfigPoolTypeInteger is a pool of integers, such as VNIs
	SiteConfigPoolTypeInteger = "Integer"
	// SiteConfigPoolTypeIpv4 is a pool of IPv4 addresses
	SiteConfigPoolTypeIpv4 = "Ipv4"
	// SiteConfigPoolTypeIpv6 is a pool of IPv6 addresses
	SiteConfigPoolTypeIpv6 = "Ipv6"
	// SiteConfigPoolTypeIpv6Prefix is a pool of IPv6 prefixes
	SiteConfigPoolTypeIpv6Prefix = "Ipv6Prefix"

	// SiteConfigResourcePoolBackendTypeIntegrated allocates from Core's own database
	SiteConfigResourcePoolBackendTypeIntegrated = "Integrated"
	// SiteConfigResourcePoolBackendTypeGrpc allocates through a remote gRPC service
	SiteConfigResourcePoolBackendTypeGrpc = "Grpc"

	// SiteConfigNetworkTypeAdmin is the admin network segment
	SiteConfigNetworkTypeAdmin = "Admin"
	// SiteConfigNetworkTypeUnderlay is an underlay network segment
	SiteConfigNetworkTypeUnderlay = "Underlay"
	// SiteConfigNetworkTypeHostInband is a network segment hosts reach in-band
	SiteConfigNetworkTypeHostInband = "HostInband"

	// SiteConfigNetworkAllocationStrategyDynamic hands out addresses from the segment's pool
	SiteConfigNetworkAllocationStrategyDynamic = "Dynamic"
	// SiteConfigNetworkAllocationStrategyReserved serves only reserved addresses
	SiteConfigNetworkAllocationStrategyReserved = "Reserved"

	// SiteConfigPrefixMatchTypeGe matches the prefix and every more specific prefix it contains
	SiteConfigPrefixMatchTypeGe = "Ge"
	// SiteConfigPrefixMatchTypeLe matches contained prefixes up to maxPrefixLength
	SiteConfigPrefixMatchTypeLe = "Le"
	// SiteConfigPrefixMatchTypeExact matches only the prefix itself
	SiteConfigPrefixMatchTypeExact = "Exact"
)

// APISiteConfigRange is one declared range of pool values. Both bounds are
// part of the range.
type APISiteConfigRange struct {
	// First is the first value of the range
	First string `json:"first"`
	// Last is the last value of the range
	Last string `json:"last"`
	// AutoAssign is true when Core hands out values of the range on its own
	AutoAssign bool `json:"autoAssign"`
}

// APISiteConfigIbConfig holds the InfiniBand fabric management settings.
type APISiteConfigIbConfig struct {
	// MaxPartitionPerTenant is the maximum number of InfiniBand Partitions per Tenant
	MaxPartitionPerTenant int32 `json:"maxPartitionPerTenant"`
	// Enabled is true when Core manages InfiniBand fabrics
	Enabled bool `json:"enabled"`
	// AllowInsecure is true when a fabric configuration that does not meet the Tenant isolation requirements is accepted
	AllowInsecure bool `json:"allowInsecure"`
	// Mtu is the maximum transmission unit of fabric traffic in KiB
	Mtu int32 `json:"mtu"`
	// RateLimit is the rate limit of fabric traffic in Gb/s
	RateLimit int32 `json:"rateLimit"`
	// ServiceLevel is the quality of service level of InfiniBand packets
	ServiceLevel int32 `json:"serviceLevel"`
	// FabricMonitorRunInterval is the interval between fabric monitor runs in seconds
	FabricMonitorRunInterval int64 `json:"fabricMonitorRunInterval"`
}

// APISiteConfigIbFabric is one declared InfiniBand fabric.
type APISiteConfigIbFabric struct {
	// Name is the name of the fabric
	Name string `json:"name"`
	// Endpoints are the UFM endpoint addresses of the fabric
	Endpoints []string `json:"endpoints"`
	// Pkeys are the declared PKey ranges of the fabric
	Pkeys []APISiteConfigRange `json:"pkeys"`
	// Backend is the name of the resource pool backend that allocates the fabric's PKeys, nil when not set
	Backend *string `json:"backend"`
	// RemotePool is the name the backend knows the PKey pool by, nil when not set
	RemotePool *string `json:"remotePool"`
}

// APISiteConfigPool is one declared resource pool.
type APISiteConfigPool struct {
	// Name is the name of the pool
	Name string `json:"name"`
	// Type is the type of the values the pool holds
	Type string `json:"type"`
	// Ranges are the declared value ranges of the pool
	Ranges []APISiteConfigRange `json:"ranges"`
	// Prefix is the prefix whose addresses the pool holds, nil when the pool declares ranges
	Prefix *string `json:"prefix"`
	// DelegatePrefixLen is the length of the prefixes an IPv6 prefix pool delegates, nil when not set
	DelegatePrefixLen *uint32 `json:"delegatePrefixLen"`
	// Backend is the name of the resource pool backend that allocates the pool's values, nil when not set
	Backend *string `json:"backend"`
	// RemotePool is the name the backend knows the pool by, nil when not set
	RemotePool *string `json:"remotePool"`
}

// APISiteConfigResourcePoolBackend is one named resource pool backend.
type APISiteConfigResourcePoolBackend struct {
	// Name is the name of the backend
	Name string `json:"name"`
	// Type is the allocator the backend uses
	Type string `json:"type"`
	// Endpoint is the origin of the remote allocator, nil for an Integrated backend
	Endpoint *string `json:"endpoint"`
	// TLS names the TLS files for the connection to the remote allocator, nil when not set
	TLS *APISiteConfigResourcePoolTLS `json:"tls"`
}

// APISiteConfigResourcePoolTLS names the TLS files of a resource pool backend.
// It holds file paths, never file contents.
type APISiteConfigResourcePoolTLS struct {
	// CaCertFile is the path of the CA bundle that validates the remote allocator, nil when not set
	CaCertFile *string `json:"caCertFile"`
	// ClientCertFile is the path of the client certificate chain, nil when not set
	ClientCertFile *string `json:"clientCertFile"`
	// ClientKeyFile is the path of the client private key, nil when not set
	ClientKeyFile *string `json:"clientKeyFile"`
}

// APISiteConfigNetwork is one network segment declared for creation at startup.
type APISiteConfigNetwork struct {
	// Name is the name of the network segment
	Name string `json:"name"`
	// Type is the type of the network segment
	Type string `json:"type"`
	// Prefix is the prefix of the segment in CIDR notation
	Prefix string `json:"prefix"`
	// PrefixV6 is the IPv6 prefix of a dual-stack segment, nil when not set
	PrefixV6 *string `json:"prefixV6"`
	// Gateway is the gateway address of the prefix, nil when not set
	Gateway *string `json:"gateway"`
	// Dhcpv6LinkAddress is the DHCPv6 relay link address that identifies the segment, nil when not set
	Dhcpv6LinkAddress *string `json:"dhcpv6LinkAddress"`
	// Mtu is the maximum transmission unit of the segment in bytes
	Mtu int32 `json:"mtu"`
	// ReserveFirst is the number of addresses skipped at the start of the prefix
	ReserveFirst int32 `json:"reserveFirst"`
	// AllocationStrategy is how DHCP hands out addresses on the segment
	AllocationStrategy string `json:"allocationStrategy"`
	// InferSlaacEui64Addresses is true when Core infers modified EUI-64 SLAAC addresses for stateless DHCPv6 clients
	InferSlaacEui64Addresses bool `json:"inferSlaacEui64Addresses"`
	// VpcName is the name of the declared VPC the segment is attached to, nil when not set
	VpcName *string `json:"vpcName"`
}

// APISiteConfigVpc is one VPC declared for creation at startup.
type APISiteConfigVpc struct {
	// Name is the name of the VPC
	Name string `json:"name"`
	// OrganizationID is the organization that owns the VPC, nil when not set
	OrganizationID *string `json:"organizationId"`
	// NetworkVirtualizationType is the network virtualization type of the VPC
	NetworkVirtualizationType string `json:"networkVirtualizationType"`
	// RoutingProfileType is the name of the routing profile the VPC uses, nil when not set
	RoutingProfileType *string `json:"routingProfileType"`
	// RoutingProfileOverrides are the routing-profile properties set directly on the VPC, nil when not set
	RoutingProfileOverrides *APISiteConfigVpcRoutingProfileOverrides `json:"routingProfileOverrides"`
	// Vni is the VNI requested for the VPC, nil when Core allocates one
	Vni *int32 `json:"vni"`
}

// APISiteConfigRouteTarget is a BGP route target.
type APISiteConfigRouteTarget struct {
	// ASN is the Autonomous System Number of the route target
	ASN uint32 `json:"asn"`
	// VNI is the literal local-administrator value, nil when not set
	VNI *uint32 `json:"vni"`
	// VniSelf is true when the local-administrator value is the VPC's own L3 VNI
	VniSelf bool `json:"vniSelf"`
}

// APISiteConfigPrefixRouteTarget adds route targets to the exports of matching
// prefixes.
type APISiteConfigPrefixRouteTarget struct {
	// Prefix is the prefix to match in CIDR notation
	Prefix string `json:"prefix"`
	// MatchType is how a route's prefix is compared with Prefix
	MatchType string `json:"matchType"`
	// MaxPrefixLength is the longest matching prefix length for the Le match type, nil when not set
	MaxPrefixLength *uint32 `json:"maxPrefixLength"`
	// RouteTargets are the route targets added to a matching export
	RouteTargets []APISiteConfigRouteTarget `json:"routeTargets"`
}

// APISiteConfigVpcRoutingProfileOverrides holds the routing-profile properties
// a declared VPC sets itself. A nil property is inherited from the VPC's
// routing profile.
type APISiteConfigVpcRoutingProfileOverrides struct {
	// RouteTargetImports are the route targets imported by the DPU VRF
	RouteTargetImports *[]APISiteConfigRouteTarget `json:"routeTargetImports"`
	// RouteTargetsOnExports are the route targets applied to routes the DPU exports
	RouteTargetsOnExports *[]APISiteConfigRouteTarget `json:"routeTargetsOnExports"`
	// RouteTargetsOnExportsByPrefix are the route targets added to the exports of matching prefixes
	RouteTargetsOnExportsByPrefix *[]APISiteConfigPrefixRouteTarget `json:"routeTargetsOnExportsByPrefix"`
	// LeakDefaultRouteFromUnderlay is true when the underlay default route is imported into the Tenant VRF
	LeakDefaultRouteFromUnderlay *bool `json:"leakDefaultRouteFromUnderlay"`
	// LeakTenantHostRoutesToUnderlay is true when Tenant host routes are exported into the underlay
	LeakTenantHostRoutesToUnderlay *bool `json:"leakTenantHostRoutesToUnderlay"`
	// TenantLeakCommunitiesAccepted is true when route-leak communities sent by a host are honored
	TenantLeakCommunitiesAccepted *bool `json:"tenantLeakCommunitiesAccepted"`
	// AcceptedLeaksFromUnderlay are the prefixes allowed to leak from the underlay into the Tenant VRF
	AcceptedLeaksFromUnderlay *[]string `json:"acceptedLeaksFromUnderlay"`
	// AllowedAnycastPrefixes are the prefixes Tenant hosts may announce as anycast routes
	AllowedAnycastPrefixes *[]string `json:"allowedAnycastPrefixes"`
}

// APISiteConfigRoutingProfile holds the properties of a routing profile. A nil
// property is not set in the config, in which case Core applies its default.
type APISiteConfigRoutingProfile struct {
	// RouteTargetImports are the route targets imported by the DPU VRF
	RouteTargetImports *[]APISiteConfigRouteTarget `json:"routeTargetImports"`
	// RouteTargetsOnExports are the route targets applied to routes the DPU exports
	RouteTargetsOnExports *[]APISiteConfigRouteTarget `json:"routeTargetsOnExports"`
	// RouteTargetsOnExportsByPrefix are the route targets added to the exports of matching prefixes
	RouteTargetsOnExportsByPrefix *[]APISiteConfigPrefixRouteTarget `json:"routeTargetsOnExportsByPrefix"`
	// Internal is true for a profile of internal VPCs
	Internal *bool `json:"internal"`
	// TenantPrefixOverlapEligible is true when VPCs of the profile opt into Tenant prefix reuse checks
	TenantPrefixOverlapEligible bool `json:"tenantPrefixOverlapEligible"`
	// LeakDefaultRouteFromUnderlay is true when the underlay default route is imported into the Tenant VRF
	LeakDefaultRouteFromUnderlay *bool `json:"leakDefaultRouteFromUnderlay"`
	// LeakTenantHostRoutesToUnderlay is true when Tenant host routes are exported into the underlay
	LeakTenantHostRoutesToUnderlay *bool `json:"leakTenantHostRoutesToUnderlay"`
	// TenantLeakCommunitiesAccepted is true when route-leak communities sent by a host are honored
	TenantLeakCommunitiesAccepted *bool `json:"tenantLeakCommunitiesAccepted"`
	// AcceptedLeaksFromUnderlay are the prefixes allowed to leak from the underlay into the Tenant VRF
	AcceptedLeaksFromUnderlay *[]string `json:"acceptedLeaksFromUnderlay"`
	// AllowedAnycastPrefixes are the prefixes Tenant hosts may announce as anycast routes
	AllowedAnycastPrefixes *[]string `json:"allowedAnycastPrefixes"`
	// AccessTier controls which Tenants can use the profile, where a lower value grants broader access
	AccessTier *uint32 `json:"accessTier"`
}

// APISiteConfigNamedRoutingProfile is one named routing profile.
type APISiteConfigNamedRoutingProfile struct {
	// Name is the name of the routing profile
	Name string `json:"name"`
	APISiteConfigRoutingProfile
}

// APISiteConfigFnn holds the Fabric Nearest Neighbor (FNN) settings.
type APISiteConfigFnn struct {
	// AdminVpc holds the FNN settings of the admin network VPC, nil when not set
	AdminVpc *APISiteConfigFnnAdminVpc `json:"adminVpc"`
	// CommonInternalRouteTarget is the route target added to internal Tenant routes on export, nil when not set
	CommonInternalRouteTarget *APISiteConfigRouteTarget `json:"commonInternalRouteTarget"`
	// AdditionalRouteTargetImports are the route targets imported on DPU VRFs in addition to the per-VPC ones
	AdditionalRouteTargetImports []APISiteConfigRouteTarget `json:"additionalRouteTargetImports"`
	// RoutingProfiles are the named routing profiles
	RoutingProfiles []APISiteConfigNamedRoutingProfile `json:"routingProfiles"`
	// UseVpcVrfLoopback is true when Core allocates a loopback address for each VPC VRF
	UseVpcVrfLoopback bool `json:"useVpcVrfLoopback"`
}

// APISiteConfigFnnAdminVpc holds the FNN settings of the admin network VPC.
type APISiteConfigFnnAdminVpc struct {
	// Enabled is true when FNN applies to the admin network
	Enabled bool `json:"enabled"`
	// L3Only is true when the admin host link is routed without an L2VNI or VLAN SVI
	L3Only bool `json:"l3Only"`
	// VpcVni is the VNI of the admin network VPC, nil when not set
	VpcVni *uint32 `json:"vpcVni"`
	// RoutingProfile is the routing profile of the admin network
	RoutingProfile APISiteConfigRoutingProfile `json:"routingProfile"`
}

// APISiteConfigNetworkSecurityGroup holds the Network Security Group settings.
type APISiteConfigNetworkSecurityGroup struct {
	// MaxNetworkSecurityGroupSize is the maximum number of rules a Network Security Group expands to
	MaxNetworkSecurityGroupSize uint32 `json:"maxNetworkSecurityGroupSize"`
	// StatefulAclsEnabled is true when Network Security Groups may enable stateful egress
	StatefulAclsEnabled bool `json:"statefulAclsEnabled"`
	// PolicyOverrides are the rules applied before the rules of every Network Security Group
	PolicyOverrides []APINetworkSecurityGroupRule `json:"policyOverrides"`
}

// newAPISiteConfigRanges maps declared ranges. A nil list becomes an empty one.
func newAPISiteConfigRanges(ranges []*corev1.SiteConfigRange) []APISiteConfigRange {
	apiRanges := make([]APISiteConfigRange, 0, len(ranges))
	for _, r := range ranges {
		apiRanges = append(apiRanges, APISiteConfigRange{
			First:      r.GetFirst(),
			Last:       r.GetLast(),
			AutoAssign: r.GetAutoAssign(),
		})
	}
	return apiRanges
}

// newAPISiteConfigIbConfig maps the InfiniBand settings, nil when Core reports none.
func newAPISiteConfigIbConfig(ibConfig *corev1.SiteConfigIbConfig) *APISiteConfigIbConfig {
	if ibConfig == nil {
		return nil
	}
	return &APISiteConfigIbConfig{
		MaxPartitionPerTenant:    ibConfig.GetMaxPartitionPerTenant(),
		Enabled:                  ibConfig.GetEnabled(),
		AllowInsecure:            ibConfig.GetAllowInsecure(),
		Mtu:                      ibConfig.GetMtu(),
		RateLimit:                ibConfig.GetRateLimit(),
		ServiceLevel:             ibConfig.GetServiceLevel(),
		FabricMonitorRunInterval: ibConfig.GetFabricMonitorRunInterval().GetSeconds(),
	}
}

// newAPISiteConfigIbFabrics maps the declared InfiniBand fabrics.
func newAPISiteConfigIbFabrics(fabrics []*corev1.SiteConfigIbFabric) []APISiteConfigIbFabric {
	apiFabrics := make([]APISiteConfigIbFabric, 0, len(fabrics))
	for _, fabric := range fabrics {
		apiFabrics = append(apiFabrics, APISiteConfigIbFabric{
			Name:       fabric.GetName(),
			Endpoints:  append([]string{}, fabric.GetEndpoints()...),
			Pkeys:      newAPISiteConfigRanges(fabric.GetPkeys()),
			Backend:    fabric.Backend,
			RemotePool: fabric.RemotePool,
		})
	}
	return apiFabrics
}

// newAPISiteConfigPools maps the declared resource pools.
func newAPISiteConfigPools(pools []*corev1.SiteConfigPool) []APISiteConfigPool {
	apiPools := make([]APISiteConfigPool, 0, len(pools))
	for _, pool := range pools {
		apiPools = append(apiPools, APISiteConfigPool{
			Name:              pool.GetName(),
			Type:              siteConfigPoolTypeFromProto(pool.GetType()),
			Ranges:            newAPISiteConfigRanges(pool.GetRanges()),
			Prefix:            pool.Prefix,
			DelegatePrefixLen: pool.DelegatePrefixLen,
			Backend:           pool.Backend,
			RemotePool:        pool.RemotePool,
		})
	}
	return apiPools
}

// newAPISiteConfigResourcePoolBackends maps the named resource pool backends.
func newAPISiteConfigResourcePoolBackends(backends []*corev1.SiteConfigResourcePoolBackend) []APISiteConfigResourcePoolBackend {
	apiBackends := make([]APISiteConfigResourcePoolBackend, 0, len(backends))
	for _, backend := range backends {
		var tls *APISiteConfigResourcePoolTLS
		if backend.GetTls() != nil {
			tls = &APISiteConfigResourcePoolTLS{
				CaCertFile:     backend.GetTls().CaCertFile,
				ClientCertFile: backend.GetTls().ClientCertFile,
				ClientKeyFile:  backend.GetTls().ClientKeyFile,
			}
		}
		apiBackends = append(apiBackends, APISiteConfigResourcePoolBackend{
			Name:     backend.GetName(),
			Type:     siteConfigResourcePoolBackendTypeFromProto(backend.GetType()),
			Endpoint: backend.Endpoint,
			TLS:      tls,
		})
	}
	return apiBackends
}

// newAPISiteConfigNetworks maps the declared network segments.
func newAPISiteConfigNetworks(networks []*corev1.SiteConfigNetwork) []APISiteConfigNetwork {
	apiNetworks := make([]APISiteConfigNetwork, 0, len(networks))
	for _, network := range networks {
		apiNetworks = append(apiNetworks, APISiteConfigNetwork{
			Name:                     network.GetName(),
			Type:                     siteConfigNetworkTypeFromProto(network.GetType()),
			Prefix:                   network.GetPrefix(),
			PrefixV6:                 network.PrefixV6,
			Gateway:                  network.Gateway,
			Dhcpv6LinkAddress:        network.Dhcpv6LinkAddress,
			Mtu:                      network.GetMtu(),
			ReserveFirst:             network.GetReserveFirst(),
			AllocationStrategy:       siteConfigNetworkAllocationStrategyFromProto(network.GetAllocationStrategy()),
			InferSlaacEui64Addresses: network.GetInferSlaacEui64Addresses(),
			VpcName:                  network.VpcName,
		})
	}
	return apiNetworks
}

// newAPISiteConfigVpcs maps the declared VPCs. The network virtualization
// type keeps its Core name, which is also the name the VPC endpoints use.
func newAPISiteConfigVpcs(vpcs []*corev1.SiteConfigVpc) []APISiteConfigVpc {
	apiVpcs := make([]APISiteConfigVpc, 0, len(vpcs))
	for _, vpc := range vpcs {
		var overrides *APISiteConfigVpcRoutingProfileOverrides
		if protoOverrides := vpc.GetRoutingProfileOverrides(); protoOverrides != nil {
			overrides = &APISiteConfigVpcRoutingProfileOverrides{
				RouteTargetImports:             newAPISiteConfigOptionalRouteTargets(protoOverrides.GetRouteTargetImports()),
				RouteTargetsOnExports:          newAPISiteConfigOptionalRouteTargets(protoOverrides.GetRouteTargetsOnExports()),
				RouteTargetsOnExportsByPrefix:  newAPISiteConfigOptionalPrefixRouteTargets(protoOverrides.GetRouteTargetsOnExportsByPrefix()),
				LeakDefaultRouteFromUnderlay:   protoOverrides.LeakDefaultRouteFromUnderlay,
				LeakTenantHostRoutesToUnderlay: protoOverrides.LeakTenantHostRoutesToUnderlay,
				TenantLeakCommunitiesAccepted:  protoOverrides.TenantLeakCommunitiesAccepted,
				AcceptedLeaksFromUnderlay:      newAPISiteConfigOptionalPrefixes(protoOverrides.GetAcceptedLeaksFromUnderlay()),
				AllowedAnycastPrefixes:         newAPISiteConfigOptionalPrefixes(protoOverrides.GetAllowedAnycastPrefixes()),
			}
		}
		apiVpcs = append(apiVpcs, APISiteConfigVpc{
			Name:                      vpc.GetName(),
			OrganizationID:            vpc.OrganizationId,
			NetworkVirtualizationType: vpc.GetNetworkVirtualizationType().String(),
			RoutingProfileType:        vpc.RoutingProfileType,
			RoutingProfileOverrides:   overrides,
			Vni:                       vpc.Vni,
		})
	}
	return apiVpcs
}

// newAPISiteConfigRouteTarget maps one route target.
func newAPISiteConfigRouteTarget(target *corev1.RouteTarget) APISiteConfigRouteTarget {
	return APISiteConfigRouteTarget{
		ASN:     target.GetAsn(),
		VNI:     target.Vni,
		VniSelf: target.GetVniSelf(),
	}
}

// newAPISiteConfigRouteTargets maps route targets. A nil list becomes an empty one.
func newAPISiteConfigRouteTargets(targets []*corev1.RouteTarget) []APISiteConfigRouteTarget {
	apiTargets := make([]APISiteConfigRouteTarget, 0, len(targets))
	for _, target := range targets {
		apiTargets = append(apiTargets, newAPISiteConfigRouteTarget(target))
	}
	return apiTargets
}

// newAPISiteConfigOptionalRouteTargets keeps a list that is not set apart from
// an empty one: nil when Core reports no list.
func newAPISiteConfigOptionalRouteTargets(targets *corev1.RouteTargets) *[]APISiteConfigRouteTarget {
	if targets == nil {
		return nil
	}
	apiTargets := newAPISiteConfigRouteTargets(targets.GetValues())
	return &apiTargets
}

// newAPISiteConfigOptionalPrefixRouteTargets maps per-prefix export route
// targets, nil when Core reports no list.
func newAPISiteConfigOptionalPrefixRouteTargets(entries *corev1.PrefixRouteTargets) *[]APISiteConfigPrefixRouteTarget {
	if entries == nil {
		return nil
	}
	apiEntries := make([]APISiteConfigPrefixRouteTarget, 0, len(entries.GetValues()))
	for _, entry := range entries.GetValues() {
		apiEntries = append(apiEntries, APISiteConfigPrefixRouteTarget{
			Prefix:          entry.GetPrefix(),
			MatchType:       siteConfigPrefixMatchTypeFromProto(entry.GetMatchType()),
			MaxPrefixLength: entry.MaxPrefixLength,
			RouteTargets:    newAPISiteConfigRouteTargets(entry.GetRouteTargets()),
		})
	}
	return &apiEntries
}

// newAPISiteConfigOptionalPrefixes maps a prefix list, nil when Core reports
// no list.
func newAPISiteConfigOptionalPrefixes(entries *corev1.PrefixFilterPolicyEntries) *[]string {
	if entries == nil {
		return nil
	}
	prefixes := make([]string, 0, len(entries.GetValues()))
	for _, entry := range entries.GetValues() {
		prefixes = append(prefixes, entry.GetPrefix())
	}
	return &prefixes
}

// newAPISiteConfigRoutingProfile maps the properties of a routing profile.
func newAPISiteConfigRoutingProfile(profile *corev1.NamedRoutingProfileConfig) APISiteConfigRoutingProfile {
	if profile == nil {
		return APISiteConfigRoutingProfile{}
	}
	return APISiteConfigRoutingProfile{
		RouteTargetImports:             newAPISiteConfigOptionalRouteTargets(profile.GetRouteTargetImports()),
		RouteTargetsOnExports:          newAPISiteConfigOptionalRouteTargets(profile.GetRouteTargetsOnExports()),
		RouteTargetsOnExportsByPrefix:  newAPISiteConfigOptionalPrefixRouteTargets(profile.GetRouteTargetsOnExportsByPrefix()),
		Internal:                       profile.Internal,
		TenantPrefixOverlapEligible:    profile.GetTenantPrefixOverlapEligible(),
		LeakDefaultRouteFromUnderlay:   profile.LeakDefaultRouteFromUnderlay,
		LeakTenantHostRoutesToUnderlay: profile.LeakTenantHostRoutesToUnderlay,
		TenantLeakCommunitiesAccepted:  profile.TenantLeakCommunitiesAccepted,
		AcceptedLeaksFromUnderlay:      newAPISiteConfigOptionalPrefixes(profile.GetAcceptedLeaksFromUnderlay()),
		AllowedAnycastPrefixes:         newAPISiteConfigOptionalPrefixes(profile.GetAllowedAnycastPrefixes()),
		AccessTier:                     profile.AccessTier,
	}
}

// newAPISiteConfigFnn maps the FNN settings, nil when Core reports none.
func newAPISiteConfigFnn(fnn *corev1.SiteConfigFnn) *APISiteConfigFnn {
	if fnn == nil {
		return nil
	}
	var adminVpc *APISiteConfigFnnAdminVpc
	if protoAdminVpc := fnn.GetAdminVpc(); protoAdminVpc != nil {
		adminVpc = &APISiteConfigFnnAdminVpc{
			Enabled:        protoAdminVpc.GetEnabled(),
			L3Only:         protoAdminVpc.GetL3Only(),
			VpcVni:         protoAdminVpc.VpcVni,
			RoutingProfile: newAPISiteConfigRoutingProfile(protoAdminVpc.GetRoutingProfile()),
		}
	}
	var commonInternalRouteTarget *APISiteConfigRouteTarget
	if target := fnn.GetCommonInternalRouteTarget(); target != nil {
		apiTarget := newAPISiteConfigRouteTarget(target)
		commonInternalRouteTarget = &apiTarget
	}
	routingProfiles := make([]APISiteConfigNamedRoutingProfile, 0, len(fnn.GetRoutingProfiles()))
	for _, profile := range fnn.GetRoutingProfiles() {
		routingProfiles = append(routingProfiles, APISiteConfigNamedRoutingProfile{
			Name:                        profile.GetName(),
			APISiteConfigRoutingProfile: newAPISiteConfigRoutingProfile(profile.GetConfig()),
		})
	}
	return &APISiteConfigFnn{
		AdminVpc:                     adminVpc,
		CommonInternalRouteTarget:    commonInternalRouteTarget,
		AdditionalRouteTargetImports: newAPISiteConfigRouteTargets(fnn.GetAdditionalRouteTargetImports()),
		RoutingProfiles:              routingProfiles,
		UseVpcVrfLoopback:            fnn.GetUseVpcVrfLoopback(),
	}
}

// newAPISiteConfigNetworkSecurityGroup maps the Network Security Group
// settings. Core always reports them.
func newAPISiteConfigNetworkSecurityGroup(nsg *corev1.SiteConfigNetworkSecurityGroup) APISiteConfigNetworkSecurityGroup {
	policyOverrides := make([]APINetworkSecurityGroupRule, 0, len(nsg.GetPolicyOverrides()))
	for _, attrs := range nsg.GetPolicyOverrides() {
		policyOverrides = append(policyOverrides, *NewAPINetworkSecurityGroupRule(attrs))
	}
	return APISiteConfigNetworkSecurityGroup{
		MaxNetworkSecurityGroupSize: nsg.GetMaxNetworkSecurityGroupSize(),
		StatefulAclsEnabled:         nsg.GetStatefulAclsEnabled(),
		PolicyOverrides:             policyOverrides,
	}
}

// siteConfigPoolTypeFromProto returns the REST name of a pool value type. An
// unknown value is returned under its Core name.
func siteConfigPoolTypeFromProto(poolType corev1.ResourcePoolType) string {
	switch poolType {
	case corev1.ResourcePoolType_Integer:
		return SiteConfigPoolTypeInteger
	case corev1.ResourcePoolType_Ipv4:
		return SiteConfigPoolTypeIpv4
	case corev1.ResourcePoolType_Ipv6:
		return SiteConfigPoolTypeIpv6
	case corev1.ResourcePoolType_Ipv6Prefix:
		return SiteConfigPoolTypeIpv6Prefix
	default:
		return poolType.String()
	}
}

// siteConfigResourcePoolBackendTypeFromProto returns the REST name of a
// backend allocator. An unknown value is returned under its Core name.
func siteConfigResourcePoolBackendTypeFromProto(kind corev1.ResourcePoolBackendKind) string {
	switch kind {
	case corev1.ResourcePoolBackendKind_RESOURCE_POOL_BACKEND_KIND_INTEGRATED:
		return SiteConfigResourcePoolBackendTypeIntegrated
	case corev1.ResourcePoolBackendKind_RESOURCE_POOL_BACKEND_KIND_GRPC:
		return SiteConfigResourcePoolBackendTypeGrpc
	default:
		return kind.String()
	}
}

// siteConfigNetworkTypeFromProto returns the REST name of a network segment
// type. An unknown value is returned under its Core name.
func siteConfigNetworkTypeFromProto(segmentType corev1.NetworkSegmentType) string {
	switch segmentType {
	case corev1.NetworkSegmentType_ADMIN:
		return SiteConfigNetworkTypeAdmin
	case corev1.NetworkSegmentType_UNDERLAY:
		return SiteConfigNetworkTypeUnderlay
	case corev1.NetworkSegmentType_HOST_INBAND:
		return SiteConfigNetworkTypeHostInband
	default:
		return segmentType.String()
	}
}

// siteConfigNetworkAllocationStrategyFromProto returns the REST name of an
// address allocation strategy. An unknown value is returned under its Core name.
func siteConfigNetworkAllocationStrategyFromProto(strategy corev1.NetworkAllocationStrategy) string {
	switch strategy {
	case corev1.NetworkAllocationStrategy_NETWORK_ALLOCATION_STRATEGY_DYNAMIC:
		return SiteConfigNetworkAllocationStrategyDynamic
	case corev1.NetworkAllocationStrategy_NETWORK_ALLOCATION_STRATEGY_RESERVED:
		return SiteConfigNetworkAllocationStrategyReserved
	default:
		return strategy.String()
	}
}

// siteConfigPrefixMatchTypeFromProto returns the REST name of a prefix match
// type. An unknown value is returned under its Core name.
func siteConfigPrefixMatchTypeFromProto(matchType corev1.ExportPrefixMatchType) string {
	switch matchType {
	case corev1.ExportPrefixMatchType_EXPORT_PREFIX_MATCH_TYPE_GE:
		return SiteConfigPrefixMatchTypeGe
	case corev1.ExportPrefixMatchType_EXPORT_PREFIX_MATCH_TYPE_LE:
		return SiteConfigPrefixMatchTypeLe
	case corev1.ExportPrefixMatchType_EXPORT_PREFIX_MATCH_TYPE_EXACT:
		return SiteConfigPrefixMatchTypeExact
	default:
		return matchType.String()
	}
}
