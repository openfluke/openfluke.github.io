// Probe + Ensure OpenCL routing, train one NormalBP step on a two-Dense Stack.
package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/openfluke/welvet/core"
	"github.com/openfluke/welvet/layers/dense"
	"github.com/openfluke/welvet/layers/parallel"
	"github.com/openfluke/welvet/nativeopencl"
	"github.com/openfluke/welvet/quant"
	"github.com/openfluke/welvet/runtime/accel"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func supportedHost() bool {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64", "windows/amd64", "windows/arm64",
		"android/386", "android/amd64", "android/arm64":
		return true
	default:
		return false
	}
}

func newDense() (*dense.Layer, error) {
	return dense.NewConfigured(2, 2, core.ActivationTanh, core.DTypeFloat32, quant.FormatNone, []float32{.8, .12, -.15, .9})
}

func run() error {
	if !supportedHost() {
		fmt.Println("SKIP: OpenCL routing needs a supported GOOS/GOARCH + cgo")
		return nil
	}
	found := false
	for _, info := range accel.Probe() {
		if info.ID == "opencl" {
			fmt.Printf("probe opencl available=%v note=%s\n", info.Available, info.Note)
			found = info.Available
		}
	}
	if !found || !nativeopencl.LibraryPresent() {
		fmt.Println("SKIP: OpenCL library not deployed (see §118 / §120)")
		return nil
	}
	if err := accel.Ensure(core.BackendOpenCL); err != nil {
		fmt.Println("SKIP:", err)
		return nil
	}
	defer accel.Close()

	a, err := newDense()
	if err != nil {
		return err
	}
	b, err := newDense()
	if err != nil {
		return err
	}
	s, err := parallel.NewStack(a, b)
	if err != nil {
		return err
	}
	s.SetBackend(core.BackendOpenCL)
	x := &core.Tensor[float32]{Shape: []int{1, 2}, Data: []float32{.5, -.3}}
	target := &core.Tensor[float32]{Shape: []int{1, 2}, Data: []float32{.1, -.4}}
	loss, err := parallel.TrainStackMSE(s, x, target, parallel.ModeNormalBP, .03)
	if err != nil {
		return err
	}
	fmt.Printf("routed NormalBP loss=%g opencl_routing=%v\n", loss, core.OpenCLRoutingAvailable())
	return nil
}
