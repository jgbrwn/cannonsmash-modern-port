// CannonSmash Modern is a GPL-2.0-or-later port of CannonSmash by Kanna Yoshihiro.
package main

import (
	"fmt"
	"os"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "csmash:", err)
		os.Exit(1)
	}
}
