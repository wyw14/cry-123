package site

import "sync"

type Device struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Assigned bool   `json:"assigned"`
}

type Registry struct {
	mu      sync.RWMutex
	site    *Site
	nights  *NightManager
	devices map[string]Device
}

func NewRegistry(site *Site, nights *NightManager) *Registry {
	return &Registry{site: site, nights: nights, devices: map[string]Device{}}
}

func (registry *Registry) Register(device Device) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	device.Assigned = true
	registry.devices[device.ID] = device
}

func (registry *Registry) Devices() []Device {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	devices := make([]Device, 0, len(registry.devices))
	for _, device := range registry.devices {
		devices = append(devices, device)
	}
	return devices
}

func (registry *Registry) Status() map[string]any {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return map[string]any{
		"site":        registry.site.Snapshot(),
		"night":       registry.nights.Current(),
		"deviceCount": len(registry.devices),
	}
}

func (registry *Registry) IsNightActive() bool {
	return registry.nights.Current().State == "running"
}
