package inventory

import "lima-desktop/internal/lima"

// InstanceUsage holds the share of its configured CPUs, memory and disk that a
// running instance uses on this computer.
type InstanceUsage struct {
	CPU     MetricPercent
	Memory  MetricPercent
	Storage MetricPercent
}

// ComputeInstanceUsage divides what an instance uses on this computer by what
// it is configured with, limiting each share to 100%.
func ComputeInstanceUsage(
	resources lima.Resources, consumption InstanceHostConsumption, diskUsed uint64, diskUsedKnown bool,
) InstanceUsage {
	var usage InstanceUsage
	if resources.CPUs != nil && *resources.CPUs > 0 && consumption.EquivalentCPUsKnown {
		usage.CPU = share(consumption.EquivalentCPUs, float64(*resources.CPUs))
	}
	if resources.Memory != nil && *resources.Memory > 0 && consumption.MemoryKnown {
		usage.Memory = share(float64(consumption.MemoryBytes), float64(*resources.Memory))
	}
	if resources.Disk != nil && *resources.Disk > 0 && diskUsedKnown {
		usage.Storage = share(float64(diskUsed), float64(*resources.Disk))
	}
	return usage
}

func share(used, total float64) MetricPercent {
	return MetricPercent{Value: min(100, max(0, used/total*100)), Known: true}
}
