//go:build !test

package main

import (
	"context"
	"os"
)

func main() {
	Run(context.Background(), os.Exit)
}
