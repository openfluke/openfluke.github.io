// Mount one Dense layer on OpenCL GPU, forward once, SyncToGo.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/openfluke/welvet/core"
	"github.com/openfluke/welvet/layers/dense"
	"github.com/openfluke/welvet/nativeopencl"
	"github.com/openfluke/welvet/quant"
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

func run() error {
	if !supportedHost() {
		fmt.Println("SKIP: OpenCL binding needs linux/amd64, windows/amd64|arm64, or android 386/amd64/arm64 with cgo")
		return nil
	}
	fmt.Println("library", nativeopencl.DefaultLibraryPath())
	fmt.Println("present", nativeopencl.LibraryPresent())
	if !nativeopencl.LibraryPresent() {
		fmt.Println("SKIP: set WELVET_OPENCL_LIBRARY or install native/opencl/<platform>/libwelvet_opencl")
		return nil
	}

	l, err := dense.NewConfigured(2, 2, core.ActivationLinear, core.DTypeFloat32, quant.FormatNone, []float32{1, 0, 0, 1})
	if err != nil {
		return err
	}
	s, err := nativeopencl.Mount(l)
	if err != nil {
		fmt.Println("SKIP:", err)
		return nil
	}
	defer s.Close()

	fmt.Println("version", s.Version())
	fmt.Println("identity", s.Identity())
	x := &core.Tensor[float32]{Shape: []int{1, 2}, Data: []float32{0.5, -0.25}}
	y, err := s.Forward(x)
	if err != nil {
		return err
	}
	if err := s.SyncToGo(); err != nil {
		return err
	}
	fmt.Printf("input=%v output=%v\n", x.Data, y.Data)
	_ = os.Getenv("WELVET_OPENCL_LIBRARY")
	return nil
}
