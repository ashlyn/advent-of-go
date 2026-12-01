package secrets

import (
	"os"
	"strings"
)

// Session exports a variable containing a session token for AoC
var Session = strings.Trim(strings.TrimSpace(os.Getenv("ADVENT_OF_CODE_SESSION_TOKEN")), `"'`)