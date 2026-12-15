package main

import (
	"github.com/avernell/timerlens/internal/cli"
	"github.com/avernell/timerlens/internal/collector"
	"os"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, collector.Systemctl{})) }
