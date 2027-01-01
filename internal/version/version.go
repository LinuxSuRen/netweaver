package version

// Value is replaced at build time with -ldflags -X. Development builds use "dev".
var Value = "dev"

func String() string { return Value }
