package sdk

import "strings"

type SiteTopology struct {
	ParentSite string `json:"parent-site"`
}

func (st *SiteTopology) Sanitize() {
	st.ParentSite = strings.TrimSpace(st.ParentSite)
}

// SiteLocation describes the geographical information for a system site.
type SiteLocation struct {
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	Description *string  `json:"description,omitempty"`
}

// Sanitize trims all string fields in SiteLocation.
func (sl *SiteLocation) Sanitize() {
	if sl.Description != nil {
		trimmed := strings.TrimSpace(*sl.Description)
		sl.Description = &trimmed
	}
}

// SiteAddress represents the external address configuration for a system site.
type SiteAddress struct {
	DNSName *string  `json:"dnsname,omitempty"`
	IP      []string `json:"ip,omitempty"`
}

// Sanitize trims all string fields in SiteAddress.
func (sa *SiteAddress) Sanitize() {
	if sa.DNSName != nil {
		trimmed := strings.TrimSpace(*sa.DNSName)
		sa.DNSName = &trimmed
	}
	for i := range sa.IP {
		sa.IP[i] = strings.TrimSpace(sa.IP[i])
	}
}

// SiteParentClusterAddress represents the parent cluster address configuration for a system site.
type SiteParentClusterAddress struct {
	DNSName *string  `json:"dnsname,omitempty"`
	IP      []string `json:"ip,omitempty"`
	CACert  *string  `json:"ca-cert,omitempty"`
}

// Sanitize trims all string fields in SiteParentClusterAddress.
func (spca *SiteParentClusterAddress) Sanitize() {
	if spca.DNSName != nil {
		trimmed := strings.TrimSpace(*spca.DNSName)
		spca.DNSName = &trimmed
	}
	for i := range spca.IP {
		spca.IP[i] = strings.TrimSpace(spca.IP[i])
	}
	if spca.CACert != nil {
		trimmed := strings.TrimSpace(*spca.CACert)
		spca.CACert = &trimmed
	}
}

// SiteCluster represents the cluster configuration for a system site.
type SiteCluster struct {
	SiteNetworks []string `json:"site-networks,omitempty"`
}

// Sanitize trims all string fields in SiteCluster.
func (sc *SiteCluster) Sanitize() {
	for i := range sc.SiteNetworks {
		sc.SiteNetworks[i] = strings.TrimSpace(sc.SiteNetworks[i])
	}
}

// IngressIPv4Range represents an ingress IPv4 address range.
type IngressIPv4Range struct {
	Range               string            `json:"range"`
	NetworkPrefixLength *int              `json:"network-prefix-length,omitempty"`
	Labels              map[string]string `json:"labels,omitempty"`
}

// Sanitize trims all string fields in IngressIPv4Range.
func (iir *IngressIPv4Range) Sanitize() {
	iir.Range = strings.TrimSpace(iir.Range)
	if iir.Labels != nil {
		for k, v := range iir.Labels {
			iir.Labels[k] = strings.TrimSpace(v)
		}
	}
}

// IngressDHCPFQDNOption represents DHCP FQDN options for ingress.
type IngressDHCPFQDNOption struct {
	Enabled        *bool   `json:"enabled,omitempty"`
	LegacyEncoding *bool   `json:"legacy-encoding,omitempty"`
	DomainSuffix   *string `json:"domain-suffix,omitempty"`
}

// Sanitize trims all string fields in IngressDHCPFQDNOption.
func (idfo *IngressDHCPFQDNOption) Sanitize() {
	if idfo.DomainSuffix != nil {
		trimmed := strings.TrimSpace(*idfo.DomainSuffix)
		idfo.DomainSuffix = &trimmed
	}
}

// SiteHostProxyNetworkAccess represents network access rules for a host proxy.
type SiteHostProxyNetworkAccess struct {
	AllowAll      *bool             `json:"allow-all,omitempty"`
	DenyAll       *bool             `json:"deny-all,omitempty"`
	DefaultAction *string           `json:"default-action,omitempty"`
	Rules         map[string]string `json:"rules,omitempty"`
}

// Sanitize trims all string fields in SiteHostProxyNetworkAccess.
func (shpna *SiteHostProxyNetworkAccess) Sanitize() {
	if shpna.DefaultAction != nil {
		trimmed := strings.TrimSpace(*shpna.DefaultAction)
		shpna.DefaultAction = &trimmed
	}
	if shpna.Rules != nil {
		for k, v := range shpna.Rules {
			shpna.Rules[k] = strings.TrimSpace(v)
		}
	}
}

// SiteHostProxy captures host proxy configuration for a system site host.
type SiteHostProxy struct {
	ActProxy      *bool                       `json:"act-proxy,omitempty"`
	NetworkAccess *SiteHostProxyNetworkAccess `json:"network-access,omitempty"`
	APIPort       *int                        `json:"api-port,omitempty"`
	RegistryPort  *int                        `json:"registry-port,omitempty"`
	VolgaPort     *int                        `json:"volga-port,omitempty"`
}

// Sanitize trims all string fields in SiteHostProxy.
func (shp *SiteHostProxy) Sanitize() {
	if shp.NetworkAccess != nil {
		shp.NetworkAccess.Sanitize()
	}
}

// SiteHostLocalVolume represents a local volume configuration for a system site host.
type SiteHostLocalVolume struct {
	Name   string            `json:"name"`
	Path   string            `json:"path"`
	Size   *string           `json:"size,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
}

// Sanitize trims all string fields in SiteHostLocalVolume.
func (shlv *SiteHostLocalVolume) Sanitize() {
	shlv.Name = strings.TrimSpace(shlv.Name)
	shlv.Path = strings.TrimSpace(shlv.Path)
	if shlv.Size != nil {
		trimmed := strings.TrimSpace(*shlv.Size)
		shlv.Size = &trimmed
	}
	if shlv.Labels != nil {
		for k, v := range shlv.Labels {
			shlv.Labels[k] = strings.TrimSpace(v)
		}
	}
}

// SiteHostNetworkInterface represents a network interface for a system site host.
type SiteHostNetworkInterface struct {
	Name                        string             `json:"name"`
	HostInterfaceName           *string            `json:"host-interface-name,omitempty"`
	HostInterfaceByDefaultRoute *bool              `json:"host-interface-by-default-route,omitempty"`
	HostInterfaceByDestination  *string            `json:"host-interface-by-destination,omitempty"`
	IngressIPv4AddressRanges    []IngressIPv4Range `json:"ingress-ipv4-address-ranges,omitempty"`
	Labels                      map[string]string  `json:"labels,omitempty"`
}

// Sanitize trims all string fields in SiteHostNetworkInterface.
func (shni *SiteHostNetworkInterface) Sanitize() {
	shni.Name = strings.TrimSpace(shni.Name)
	if shni.HostInterfaceName != nil {
		trimmed := strings.TrimSpace(*shni.HostInterfaceName)
		shni.HostInterfaceName = &trimmed
	}
	if shni.HostInterfaceByDestination != nil {
		trimmed := strings.TrimSpace(*shni.HostInterfaceByDestination)
		shni.HostInterfaceByDestination = &trimmed
	}
	for i := range shni.IngressIPv4AddressRanges {
		shni.IngressIPv4AddressRanges[i].Sanitize()
	}
	if shni.Labels != nil {
		for k, v := range shni.Labels {
			shni.Labels[k] = strings.TrimSpace(v)
		}
	}
}

// SiteHost represents a host belonging to a system site.
type SiteHost struct {
	HostID            string                     `json:"host-id"`
	Controller        *bool                      `json:"controller,omitempty"`
	Proxy             *SiteHostProxy             `json:"proxy,omitempty"`
	Labels            map[string]string          `json:"labels,omitempty"`
	ResourceProfile   *string                    `json:"resource-profile,omitempty"`
	LocalVolumes      []SiteHostLocalVolume      `json:"local-volumes,omitempty"`
	NetworkInterfaces []SiteHostNetworkInterface `json:"network-interfaces,omitempty"`
	MaintenanceMode   *string                    `json:"maintenance-mode,omitempty"`
	Quarantined       *bool                      `json:"quarantined,omitempty"`
}

// Sanitize trims all string fields in SiteHost.
func (sh *SiteHost) Sanitize() {
	sh.HostID = strings.TrimSpace(sh.HostID)
	if sh.Proxy != nil {
		sh.Proxy.Sanitize()
	}
	if sh.Labels != nil {
		for k, v := range sh.Labels {
			sh.Labels[k] = strings.TrimSpace(v)
		}
	}
	if sh.ResourceProfile != nil {
		trimmed := strings.TrimSpace(*sh.ResourceProfile)
		sh.ResourceProfile = &trimmed
	}
	for i := range sh.LocalVolumes {
		sh.LocalVolumes[i].Sanitize()
	}
	for i := range sh.NetworkInterfaces {
		sh.NetworkInterfaces[i].Sanitize()
	}
	if sh.MaintenanceMode != nil {
		trimmed := strings.TrimSpace(*sh.MaintenanceMode)
		sh.MaintenanceMode = &trimmed
	}
}

type Site struct {
	Name                          string                    `json:"name"`
	DescriptiveName               *string                   `json:"descriptive-name,omitempty"`
	Type                          string                    `json:"type"`
	WhenDisconnected              *string                   `json:"when-disconnected,omitempty"`
	Location                      *SiteLocation             `json:"location,omitempty"`
	Description                   *string                   `json:"description,omitempty"`
	Labels                        map[string]string         `json:"labels,omitempty"`
	SystemVolumes                 []SystemVolume            `json:"system-volumes,omitempty"`
	DeviceLabels                  []DeviceLabel             `json:"device-labels,omitempty"`
	GPULabels                     []GPULabel                `json:"gpu-labels,omitempty"`
	Quarantined                   bool                      `json:"quarantined,omitempty"`
	ApplicationUpgradesBlocked    *bool                     `json:"application-upgrades-blocked,omitempty"`
	AllowLocalUnseal              bool                      `json:"allow-local-unseal,omitempty"`
	SyncTime                      *bool                     `json:"sync-time,omitempty"`
	Topology                      *SiteTopology             `json:"topology,omitempty"`
	InterClusterAddress           *SiteAddress              `json:"inter-cluster-address,omitempty"`
	ParentClusterAddress          *SiteParentClusterAddress `json:"parent-cluster-address,omitempty"`
	Cluster                       *SiteCluster              `json:"cluster,omitempty"`
	ResourceProfile               *string                   `json:"resource-profile,omitempty"`
	IngressAllocationMethod       *string                   `json:"ingress-allocation-method,omitempty"`
	IngressIPv4AddressRanges      []IngressIPv4Range        `json:"ingress-ipv4-address-ranges,omitempty"`
	IngressDHCPClientIDSitePrefix *string                   `json:"ingress-dhcp-client-id-site-prefix,omitempty"`
	IngressDHCPClientFQDNOption   *IngressDHCPFQDNOption    `json:"ingress-dhcp-client-fqdn-option,omitempty"`
	ManagementIPv4AccessList      []string                  `json:"management-ipv4-access-list,omitempty"`
	SiteProfiles                  []string                  `json:"site-profiles,omitempty"`
	Hosts                         []SiteHost                `json:"hosts,omitempty"`
}

// Sanitize trims all string fields in Site and its nested structures.
func (s *Site) Sanitize() {
	s.Name = strings.TrimSpace(s.Name)
	if s.DescriptiveName != nil {
		trimmed := strings.TrimSpace(*s.DescriptiveName)
		s.DescriptiveName = &trimmed
	}
	if s.Description != nil {
		trimmed := strings.TrimSpace(*s.Description)
		s.Description = &trimmed
	}
	s.Type = strings.TrimSpace(s.Type)
	if s.WhenDisconnected != nil {
		trimmed := strings.TrimSpace(*s.WhenDisconnected)
		s.WhenDisconnected = &trimmed
	}
	if s.IngressAllocationMethod != nil {
		trimmed := strings.TrimSpace(*s.IngressAllocationMethod)
		s.IngressAllocationMethod = &trimmed
	}

	if s.Location != nil {
		s.Location.Sanitize()
	}
	if s.Labels != nil {
		for k, v := range s.Labels {
			s.Labels[k] = strings.TrimSpace(v)
		}
	}
	for i := range s.SystemVolumes {
		s.SystemVolumes[i].Sanitize()
	}
	for i := range s.DeviceLabels {
		s.DeviceLabels[i].Sanitize()
	}
	for i := range s.GPULabels {
		s.GPULabels[i].Sanitize()
	}
	if s.Topology != nil {
		s.Topology.Sanitize()
	}
	if s.InterClusterAddress != nil {
		s.InterClusterAddress.Sanitize()
	}
	if s.ParentClusterAddress != nil {
		s.ParentClusterAddress.Sanitize()
	}
	if s.Cluster != nil {
		s.Cluster.Sanitize()
	}
	if s.ResourceProfile != nil {
		trimmed := strings.TrimSpace(*s.ResourceProfile)
		s.ResourceProfile = &trimmed
	}
	for i := range s.IngressIPv4AddressRanges {
		s.IngressIPv4AddressRanges[i].Sanitize()
	}
	if s.IngressDHCPClientIDSitePrefix != nil {
		trimmed := strings.TrimSpace(*s.IngressDHCPClientIDSitePrefix)
		s.IngressDHCPClientIDSitePrefix = &trimmed
	}
	if s.IngressDHCPClientFQDNOption != nil {
		s.IngressDHCPClientFQDNOption.Sanitize()
	}
	for i := range s.ManagementIPv4AccessList {
		s.ManagementIPv4AccessList[i] = strings.TrimSpace(s.ManagementIPv4AccessList[i])
	}
	for i := range s.SiteProfiles {
		s.SiteProfiles[i] = strings.TrimSpace(s.SiteProfiles[i])
	}
	for i := range s.Hosts {
		s.Hosts[i].Sanitize()
	}
}
