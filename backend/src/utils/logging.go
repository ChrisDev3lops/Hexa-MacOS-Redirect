package utils

import (
	"fmt"
	"strconv"
)

const (
	red   = "\x1b[31m"
	green = "\x1b[32m"
	yel   = "\x1b[33m"
	blue  = "\x1b[34m"
	reset = "\x1b[0m"
)

func LogError(message any) { fmt.Println(red + "[ERROR] " + fmt.Sprint(message) + reset) }

func Log(message any) { fmt.Println(blue + "[LOG] " + fmt.Sprint(message) + reset) }

func LogDebug(message any) { fmt.Println(green + "[DEBUG] " + fmt.Sprint(message) + reset) }

func LogXMPP(message any) { fmt.Println("\x1b[35m[XMPP] " + fmt.Sprint(message) + reset) }

func LogMatchmaker(message any) { fmt.Println("\x1b[36m[MATCHMAKER] " + fmt.Sprint(message) + reset) }

func Plain(message string) { fmt.Println(message) }

func ColorStatus(code int) string {
	s := strconv.Itoa(code)
	switch {
	case code >= 500:
		return red + s + reset
	case code >= 400:
		return yel + s + reset
	case code >= 300:
		return "\x1b[36m" + s + reset
	default:
		return green + s + reset
	}
}
