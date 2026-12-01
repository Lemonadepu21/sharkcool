package buildinfo

import "runtime"

const Release = "1.14.1"
const Version = Release + "-" + runtime.GOOS
