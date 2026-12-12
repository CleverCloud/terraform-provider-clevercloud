package pkg

import (
	"slices"
	"strings"

	"go.clever-cloud.dev/sdk/models"
)

func AddonProvidersAsList(providers []models.AddonProviderInfoFullView) []string {
	return Map(providers, func(provider models.AddonProviderInfoFullView) string {
		return provider.ID
	})
}

func LookupAddonProvider(providers []models.AddonProviderInfoFullView, providerId string) *models.AddonProviderInfoFullView {
	return First(providers, func(provider models.AddonProviderInfoFullView) bool {
		return provider.ID == providerId
	})
}

func LookupProviderPlan(provider *models.AddonProviderInfoFullView, planSlug string) *models.AddonPlanView {
	if provider == nil {
		return nil
	}

	return First(provider.Plans, func(plan models.AddonPlanView) bool {
		return strings.EqualFold(Deref(plan.Slug), planSlug)
	})
}

func ProviderPlansAsList(provider *models.AddonProviderInfoFullView) []string {
	return Map(provider.Plans, func(plan models.AddonPlanView) string {
		return Deref(plan.Slug)
	})
}

// FirstPlan returns the first plan of a provider that can be provisioned in
// region, nil when none can.
func FirstPlan(provider *models.AddonProviderInfoFullView, region string) *models.AddonPlanView {
	if provider == nil {
		return nil
	}

	return First(provider.Plans, func(plan models.AddonPlanView) bool {
		return PlanOffersZone(&plan, region)
	})
}

// PlanOffersZone reports whether the catalogue offers the plan in zone. A plan
// that lists no zone at all is not judged here: the API decides.
func PlanOffersZone(plan *models.AddonPlanView, zone string) bool {
	return len(plan.Zones) == 0 || slices.Contains(plan.Zones, zone)
}

// NoPlanInRegion words the error of a FirstPlan that found nothing.
func NoPlanInRegion(provider *models.AddonProviderInfoFullView, region string) string {
	if provider == nil || len(provider.Plans) == 0 {
		return "the add-on provider has no plan"
	}
	return "not offered in region " + region + ", available regions: " + strings.Join(ProviderZones(provider), ", ")
}

// ProviderZones lists the zones at least one plan of the provider is offered in.
func ProviderZones(provider *models.AddonProviderInfoFullView) []string {
	zones := []string{}
	if provider == nil {
		return zones
	}
	for _, plan := range provider.Plans {
		zones = append(zones, plan.Zones...)
	}
	slices.Sort(zones)
	return slices.Compact(zones)
}

// IsDedicatedPlan reports whether the plan is dedicated, from its "is-dedicated"
// feature. The catalogue encodes its computable_value two ways: "dedicated" or
// "shared" for most add-ons, and for MySQL a boolean telling whether the plan is
// shared, so "false" on a dedicated plan. Both are read. When computable_value is
// neither, the displayed value ("Dedicated" or "Shared") decides.
func IsDedicatedPlan(plan *models.AddonPlanView) bool {
	if plan == nil {
		return false
	}
	for _, feature := range plan.Features {
		if Deref(feature.NameCode) != "is-dedicated" {
			continue
		}
		switch strings.ToLower(Deref(feature.ComputableValue)) {
		case "dedicated", "false":
			return true
		case "shared", "true":
			return false
		}
		return strings.EqualFold(Deref(feature.Value), "dedicated")
	}
	return false
}

// EnvMap turns an environment listing into a map of its values by name.
func EnvMap(env []models.AddonEnvironmentView) map[string]string {
	m := make(map[string]string, len(env))
	for _, item := range env {
		m[item.Name] = item.Value
	}
	return m
}
