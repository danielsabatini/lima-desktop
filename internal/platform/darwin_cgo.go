//go:build darwin && cgo

package platform

/*
#cgo LDFLAGS: -framework CoreFoundation -framework IOKit

#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <mach/mach.h>
#include <mach/mach_host.h>
#include <mach/mach_time.h>
#include <sys/sysctl.h>
#include <sys/resource.h>
#include <net/if.h>
#include <net/route.h>
#include <libproc.h>
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/IOKitLib.h>

// cpu_ticks reads the load of the processors, summed over all of them.
static int cpu_ticks(uint64_t *total, uint64_t *idle) {
	host_cpu_load_info_data_t info;
	mach_msg_type_number_t count = HOST_CPU_LOAD_INFO_COUNT;
	if (host_statistics(mach_host_self(), HOST_CPU_LOAD_INFO, (host_info_t)&info, &count) != KERN_SUCCESS) {
		return -1;
	}
	uint64_t sum = 0;
	for (int state = 0; state < CPU_STATE_MAX; state++) {
		sum += info.cpu_ticks[state];
	}
	*total = sum;
	*idle = info.cpu_ticks[CPU_STATE_IDLE];
	return 0;
}

// vm_pages reads the page counts that make up the memory in use.
static int vm_pages(uint64_t *internal, uint64_t *purgeable, uint64_t *wired, uint64_t *compressed, uint64_t *page_size) {
	vm_statistics64_data_t info;
	mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
	if (host_statistics64(mach_host_self(), HOST_VM_INFO64, (host_info64_t)&info, &count) != KERN_SUCCESS) {
		return -1;
	}
	vm_size_t size = 0;
	if (host_page_size(mach_host_self(), &size) != KERN_SUCCESS || size == 0) {
		return -1;
	}
	*internal = info.internal_page_count;
	*purgeable = info.purgeable_count;
	*wired = info.wire_count;
	*compressed = info.compressor_page_count;
	*page_size = size;
	return 0;
}

typedef struct {
	char name[IF_NAMESIZE];
	uint64_t rx;
	uint64_t tx;
} net_counter;

// net_counters reads the 64-bit byte counters of the interfaces that are up.
// The 32-bit counters of getifaddrs wrap after 4 GiB, which a rate cannot tell
// from a reset.
static int net_counters(net_counter *out, int max) {
	int mib[6] = {CTL_NET, PF_ROUTE, 0, 0, NET_RT_IFLIST2, 0};
	size_t length = 0;
	if (sysctl(mib, 6, NULL, &length, NULL, 0) < 0 || length == 0) {
		return -1;
	}
	char *buffer = malloc(length);
	if (buffer == NULL) {
		return -1;
	}
	if (sysctl(mib, 6, buffer, &length, NULL, 0) < 0) {
		free(buffer);
		return -1;
	}
	int found = 0;
	for (char *cursor = buffer; cursor < buffer + length;) {
		struct if_msghdr *header = (struct if_msghdr *)cursor;
		if (header->ifm_msglen == 0) {
			break;
		}
		if (header->ifm_type == RTM_IFINFO2 && found < max) {
			struct if_msghdr2 *message = (struct if_msghdr2 *)header;
			if ((message->ifm_flags & IFF_UP) && !(message->ifm_flags & IFF_LOOPBACK) &&
				if_indextoname(message->ifm_index, out[found].name) != NULL) {
				out[found].rx = message->ifm_data.ifi_ibytes;
				out[found].tx = message->ifm_data.ifi_obytes;
				found++;
			}
		}
		cursor += header->ifm_msglen;
	}
	free(buffer);
	return found;
}

typedef struct {
	uint64_t id;
	uint64_t read;
	uint64_t write;
	char interconnect[64];
} disk_counter;

static int64_t dict_number(CFDictionaryRef dict, const char *key) {
	CFStringRef name = CFStringCreateWithCString(kCFAllocatorDefault, key, kCFStringEncodingUTF8);
	if (name == NULL) {
		return -1;
	}
	CFTypeRef value = CFDictionaryGetValue(dict, name);
	CFRelease(name);
	int64_t number = -1;
	if (value != NULL && CFGetTypeID(value) == CFNumberGetTypeID()) {
		CFNumberGetValue(value, kCFNumberSInt64Type, &number);
	}
	return number;
}

// interconnect writes the bus the device of a driver reports, or "" if unknown.
static void interconnect(io_registry_entry_t driver, char *out, size_t size) {
	out[0] = '\0';
	io_registry_entry_t device;
	if (IORegistryEntryGetParentEntry(driver, kIOServicePlane, &device) != KERN_SUCCESS) {
		return;
	}
	CFTypeRef properties = IORegistryEntryCreateCFProperty(device, CFSTR("Protocol Characteristics"), kCFAllocatorDefault, 0);
	IOObjectRelease(device);
	if (properties == NULL) {
		return;
	}
	if (CFGetTypeID(properties) == CFDictionaryGetTypeID()) {
		CFTypeRef bus = CFDictionaryGetValue(properties, CFSTR("Physical Interconnect"));
		if (bus != NULL && CFGetTypeID(bus) == CFStringGetTypeID()) {
			CFStringGetCString(bus, out, size, kCFStringEncodingUTF8);
		}
	}
	CFRelease(properties);
}

// disk_counters reads the byte counters of the block storage drivers.
static int disk_counters(disk_counter *out, int max) {
	io_iterator_t iterator;
	if (IOServiceGetMatchingServices(0, IOServiceMatching("IOBlockStorageDriver"), &iterator) != KERN_SUCCESS) {
		return -1;
	}
	int found = 0;
	io_registry_entry_t driver;
	while ((driver = IOIteratorNext(iterator)) != 0) {
		CFTypeRef statistics = IORegistryEntryCreateCFProperty(driver, CFSTR("Statistics"), kCFAllocatorDefault, 0);
		if (statistics != NULL && CFGetTypeID(statistics) == CFDictionaryGetTypeID() && found < max) {
			int64_t read = dict_number(statistics, "Bytes (Read)");
			int64_t write = dict_number(statistics, "Bytes (Write)");
			uint64_t id = 0;
			if (read >= 0 && write >= 0 && IORegistryEntryGetRegistryEntryID(driver, &id) == KERN_SUCCESS) {
				out[found].id = id;
				out[found].read = (uint64_t)read;
				out[found].write = (uint64_t)write;
				interconnect(driver, out[found].interconnect, sizeof(out[found].interconnect));
				found++;
			}
		}
		if (statistics != NULL) {
			CFRelease(statistics);
		}
		IOObjectRelease(driver);
	}
	IOObjectRelease(iterator);
	return found;
}

// process_usage reads the CPU time of a process in Mach clock units, the
// factors that turn them into nanoseconds, and its memory footprint, which is
// the value Activity Monitor shows.
static int process_usage(int pid, uint64_t *cpu_units, uint32_t *numer, uint32_t *denom, uint64_t *footprint) {
	struct rusage_info_v4 usage;
	if (proc_pid_rusage(pid, RUSAGE_INFO_V4, (rusage_info_t *)&usage) != 0) {
		return -1;
	}
	mach_timebase_info_data_t timebase;
	if (mach_timebase_info(&timebase) != KERN_SUCCESS) {
		return -1;
	}
	*cpu_units = usage.ri_user_time + usage.ri_system_time;
	*numer = timebase.numer;
	*denom = timebase.denom;
	*footprint = usage.ri_phys_footprint;
	return 0;
}
*/
import "C"

import "strconv"

// maxCounters bounds the interfaces and disks read at once. A computer has
// far fewer; the bound only keeps the buffers fixed.
const maxCounters = 64

// readHostCPUTicks returns the CPU ticks of the whole computer, in ticks of
// 1/100 s summed over the processors, and the idle part.
func readHostCPUTicks() (total, idle uint64, ok bool) {
	var cTotal, cIdle C.uint64_t
	if C.cpu_ticks(&cTotal, &cIdle) != 0 {
		return 0, 0, false
	}
	return uint64(cTotal), uint64(cIdle), true
}

// clockTicksPerSecond is the rate of the ticks of the processor load.
func clockTicksPerSecond() uint64 {
	if rate := C.sysconf(C._SC_CLK_TCK); rate > 0 {
		return uint64(rate)
	}
	return 0
}

// readMemoryInUse returns the memory in use, counted like Activity Monitor.
func readMemoryInUse() (used uint64, ok bool) {
	var internal, purgeable, wired, compressed, pageSize C.uint64_t
	if C.vm_pages(&internal, &purgeable, &wired, &compressed, &pageSize) != 0 {
		return 0, false
	}
	return memoryUsed(uint64(internal), uint64(purgeable), uint64(wired), uint64(compressed), uint64(pageSize)), true
}

// readNetworkCounters returns the byte counters of the network cards.
func readNetworkCounters() (map[string]HostNetCounters, bool) {
	var buffer [maxCounters]C.net_counter
	found := int(C.net_counters(&buffer[0], maxCounters))
	if found < 0 {
		return nil, false
	}
	counters := make(map[string]HostNetCounters, found)
	for _, entry := range buffer[:found] {
		name := C.GoString(&entry.name[0])
		if eligibleDarwinInterface(name) && hostDeviceName.MatchString(name) {
			counters[name] = HostNetCounters{RXBytes: uint64(entry.rx), TXBytes: uint64(entry.tx)}
		}
	}
	return counters, true
}

// readDiskCounters returns the byte counters of the physical disks, named by
// the identifier that the system gives them, which lasts until the next boot.
func readDiskCounters() (map[string]HostDiskCounters, bool) {
	var buffer [maxCounters]C.disk_counter
	found := int(C.disk_counters(&buffer[0], maxCounters))
	if found < 0 {
		return nil, false
	}
	counters := make(map[string]HostDiskCounters, found)
	for _, entry := range buffer[:found] {
		if physicalInterconnect(C.GoString(&entry.interconnect[0])) {
			counters["iokit-"+strconv.FormatUint(uint64(entry.id), 16)] = HostDiskCounters{
				ReadBytes: uint64(entry.read), WriteBytes: uint64(entry.write),
			}
		}
	}
	return counters, true
}

// readProcessUsage returns the CPU time of a process in microseconds and its
// memory footprint in bytes.
func readProcessUsage(pid int) (cpuMicros, footprint uint64, ok bool) {
	var units, memory C.uint64_t
	var numer, denom C.uint32_t
	if C.process_usage(C.int(pid), &units, &numer, &denom, &memory) != 0 {
		return 0, 0, false
	}
	return machTimeToMicros(uint64(units), uint64(numer), uint64(denom)), uint64(memory), true
}
