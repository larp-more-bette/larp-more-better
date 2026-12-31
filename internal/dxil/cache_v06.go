package dxil

import "strings"

type CachePlan struct {
	Release         string `json:"release"`
	CacheSchema     string `json:"cacheSchema"`
	ShaderBackend   string `json:"shaderBackend"`
	WorkerShards    int    `json:"workerShards"`
	RtGiPreset      string `json:"rtGiPreset"`
	OptiScalerMode  string `json:"optiScalerMode"`
	VramBudgetGB    int    `json:"vramBudgetGb"`
}

func BuildPlan(vramGB int, upscaler string, rtgi string) CachePlan {
	up := strings.ToUpper(strings.TrimSpace(upscaler))
	if up != "FSR" && up != "XESS" && up != "DLSS" {
		up = "FSR"
	}
	rt := strings.ToLower(strings.TrimSpace(rtgi))
	if rt != "low" && rt != "medium" && rt != "high" {
		rt = "medium"
	}
	shards := 4
	if vramGB >= 16 {
		shards = 8
	}
	return CachePlan{
		Release:        "v0.7.0-hotfix2",
		CacheSchema:    "cache-v06",
		ShaderBackend:  "Native-DXIL",
		WorkerShards:   shards,
		RtGiPreset:     rt,
		OptiScalerMode: up,
		VramBudgetGB:   vramGB,
	}
}
