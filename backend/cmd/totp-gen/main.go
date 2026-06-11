package main

import (
	"ecommerce/internal/util"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: totp-gen <secret>")
		os.Exit(1)
	}
	secret := os.Args[1]
	step := time.Now().Unix() / 30
	code, err := util.GenerateTOTPCode(secret, step)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Println(code)
}
