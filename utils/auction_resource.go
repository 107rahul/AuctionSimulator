package utils

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
)

// Simple resource standardization logic
func ResourceNormalize() string {
	vcpus := runtime.NumCPU()
	totalRamMB := 8192 // assume 8GB default

	if s := os.Getenv("TOTAL_RAM_MB"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			totalRamMB = v
		}
	}

	vcpuFactor := float64(vcpus) / 4.0
	ramFactor := float64(totalRamMB) / 8192.0
	scale := math.Max(0.5, (vcpuFactor+ramFactor)/2.0)
	suggested := int(math.Max(1.0, math.Floor(scale*40.0)))

	return fmt.Sprintf("vCPUs=%d, RAM_MB=%d, scale=%.2f, suggested_auctions=%d",
		vcpus, totalRamMB, scale, suggested)
}
