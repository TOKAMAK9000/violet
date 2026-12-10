package main

//go:generate go tool icon ../../assets/violet.icon ../../assets/icon.png

import (
	"cmp"
	"fmt"
	"os"

	"github.com/TOKAMAK9000/violet/internal/app/manifest"
	"github.com/TOKAMAK9000/violet/internal/ui/violet"
	"github.com/egoist/mygo"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println(cmp.Or(mygo.App.Version(), "dev"))
		return
	}
	manifest.Checked = mygo.IsDev()
	violet.MustRun()
}
