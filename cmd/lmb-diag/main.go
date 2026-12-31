package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/larpmorebetter/lmb-diag/internal/dxil"
)

func main() {
	vram := flag.Int("vram", 16, "GPU VRAM in GB")
	upscaler := flag.String("upscaler", "fsr", "OptiScaler mode (fsr|xess|dlss)")
	rtgi := flag.String("rtgi", "high", "RT/GI reflection preset (low|medium|high)")
	flag.Parse()

	plan := dxil.BuildPlan(*vram, *upscaler, *rtgi)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(plan); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		os.Exit(1)
	}
}
