package azure

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
)

// K8sMinorVersionGroup lists patch releases available under one major.minor line.
type K8sMinorVersionGroup struct {
	Minor     string
	Patches   []string
	IsPreview bool
}

// RegionKubernetesVersions is the supported version catalog for one Azure region.
type RegionKubernetesVersions struct {
	Location           string
	KubernetesOfficial []K8sMinorVersionGroup
	LongTermSupport    []K8sMinorVersionGroup
}

// ClusterUpgradeProfile is the control-plane upgrade path for one cluster.
type ClusterUpgradeProfile struct {
	CurrentVersion string
	Upgrades       []string
}

// GetRegionKubernetesVersions lists supported versions in a region (same source as az aks get-versions).
func (c *Client) GetRegionKubernetesVersions(ctx context.Context, subscriptionID, location string) (RegionKubernetesVersions, error) {
	mc, err := armcontainerservice.NewManagedClustersClient(subscriptionID, c.cred, nil)
	if err != nil {
		return RegionKubernetesVersions{}, fmt.Errorf("managed clusters client: %w", err)
	}
	resp, err := mc.ListKubernetesVersions(ctx, location, nil)
	if err != nil {
		return RegionKubernetesVersions{}, fmt.Errorf("list kubernetes versions: %w", err)
	}
	out := mapRegionKubernetesVersions(location, resp.Values)
	return out, nil
}

// GetKubernetesVersions is an alias for GetRegionKubernetesVersions.
func (c *Client) GetKubernetesVersions(ctx context.Context, subscriptionID, location string) (RegionKubernetesVersions, error) {
	return c.GetRegionKubernetesVersions(ctx, subscriptionID, location)
}

// GetClusterUpgradeProfile returns control-plane versions this cluster may upgrade to.
func (c *Client) GetClusterUpgradeProfile(ctx context.Context, subscriptionID, resourceGroup, clusterName string) (ClusterUpgradeProfile, error) {
	mc, err := armcontainerservice.NewManagedClustersClient(subscriptionID, c.cred, nil)
	if err != nil {
		return ClusterUpgradeProfile{}, err
	}
	resp, err := mc.GetUpgradeProfile(ctx, resourceGroup, clusterName, nil)
	if err != nil {
		return ClusterUpgradeProfile{}, fmt.Errorf("get upgrade profile: %w", err)
	}
	out := ClusterUpgradeProfile{}
	if resp.Properties != nil && resp.Properties.ControlPlaneProfile != nil {
		cp := resp.Properties.ControlPlaneProfile
		out.CurrentVersion = deref(cp.KubernetesVersion)
		for _, u := range cp.Upgrades {
			if u == nil || u.KubernetesVersion == nil {
				continue
			}
			out.Upgrades = append(out.Upgrades, *u.KubernetesVersion)
		}
	}
	sort.Slice(out.Upgrades, func(i, j int) bool {
		return compareVersions(out.Upgrades[i], out.Upgrades[j]) < 0
	})
	return out, nil
}

func mapRegionKubernetesVersions(location string, values []*armcontainerservice.KubernetesVersion) RegionKubernetesVersions {
	out := RegionKubernetesVersions{Location: location}

	for _, kv := range values {
		if kv == nil || kv.Version == nil {
			continue
		}
		minor := strings.TrimSpace(*kv.Version)
		isPreview := kv.IsPreview != nil && *kv.IsPreview
		hasOfficial := false
		hasLTS := false
		if kv.Capabilities != nil {
			for _, sp := range kv.Capabilities.SupportPlan {
				if sp == nil {
					continue
				}
				switch *sp {
				case armcontainerservice.KubernetesSupportPlanKubernetesOfficial:
					hasOfficial = true
				case armcontainerservice.KubernetesSupportPlanAKSLongTermSupport:
					hasLTS = true
				}
			}
		}
		if len(kv.PatchVersions) == 0 {
			continue
		}

		var patches []string
		for _, patchKey := range sortedPatchKeys(minor, kv.PatchVersions) {
			patches = append(patches, fullPatchVersion(minor, patchKey))
		}

		group := K8sMinorVersionGroup{
			Minor:     minor,
			Patches:   patches,
			IsPreview: isPreview,
		}
		if hasOfficial {
			out.KubernetesOfficial = append(out.KubernetesOfficial, group)
		}
		if hasLTS {
			out.LongTermSupport = append(out.LongTermSupport, group)
		}
	}

	sortMinorGroupsDesc(out.KubernetesOfficial)
	sortMinorGroupsDesc(out.LongTermSupport)
	return out
}

func fullPatchVersion(minor, patchKey string) string {
	patchKey = strings.TrimSpace(patchKey)
	// API keys are either patch-only ("6") or full semver ("1.36.6").
	if strings.Count(patchKey, ".") >= 2 {
		return patchKey
	}
	return minor + "." + patchKey
}

func sortMinorGroupsDesc(groups []K8sMinorVersionGroup) {
	sort.Slice(groups, func(i, j int) bool {
		return compareVersions(groups[i].Minor, groups[j].Minor) > 0
	})
}

func sortedPatchKeys(minor string, m map[string]*armcontainerservice.KubernetesPatchVersion) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return compareVersions(fullPatchVersion(minor, keys[i]), fullPatchVersion(minor, keys[j])) < 0
	})
	return keys
}

func comparePatchVersion(a, b string) int {
	return compareVersions(a, b)
}

func compareVersions(a, b string) int {
	pa := parseVersionParts(a)
	pb := parseVersionParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] - pb[i]
		}
	}
	return 0
}

func parseVersionParts(v string) [3]int {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	parts := strings.Split(v, ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		out[i], _ = strconv.Atoi(parts[i])
	}
	return out
}
