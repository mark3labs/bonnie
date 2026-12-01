package skillfs

// Entry describes one direct child without following links.
type Entry struct {
	Name string
	Kind string
}

// File contains bounded bytes and an identity for stability checks.
type File struct {
	Data     []byte
	Identity string
}
