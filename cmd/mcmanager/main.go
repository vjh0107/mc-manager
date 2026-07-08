package main

import "junhyung.kr/mc-manager/mcmanager"

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() { mcmanager.Run(version, buildTime) }
