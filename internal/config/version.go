package config

// Build information, set at build time with -ldflags -X.
// Only the CLI's version string reads these.
var (
	// Version contains the current version of nirimgr.
	Version = "dev"
	// BuildDate is the date when nirimgr was built.
	BuildDate = "unknown"
	// CommitSHA contains the build commit SHA hash.
	CommitSHA = "unknown"
)
