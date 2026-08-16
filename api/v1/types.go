package v1

type OSImageSpec struct {
	FileName string `json:"filename"`
	FilePath string `json:"filepath,omitempty"`
}

type NetworkSpec struct {
	Bridge string `json:"bridge"`
	VLANID *int32 `json:"vlanId,omitempty"`
}

type CPUSpec struct {
	Cores int32 `json:"cores"`
}

type MemorySpec struct {
	SizeGiB int32 `json:"sizeGiB"`
}

type DiskSpec struct {
	SizeGiB int32 `json:"sizeGiB"`
}

type MachineHardwareSpec struct {
	CPU     CPUSpec     `json:"cpu"`
	Memory  MemorySpec  `json:"memory"`
	Disk    DiskSpec    `json:"disk"`
	Network NetworkSpec `json:"network"`
	OS      OSImageSpec `json:"os"`
}

type MachineTemplateRef struct {
	Name string `json:"name"`
}
