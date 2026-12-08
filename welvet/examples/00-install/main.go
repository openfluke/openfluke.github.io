package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Welvet v1.8.2 · install chapter")
	fmt.Printf("host %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Println("module: go get github.com/openfluke/welvet@v1.8.2")
	fmt.Println("scripts: https://github.com/openfluke/example/tree/main/install")
	fmt.Println("activate: source example/install/scripts/activate.sh list")
	fmt.Println("windows:  . .\\example\\install\\scripts\\activate.ps1 list")
	fmt.Println("probe:    cd example/install/probe && go run .")
}
