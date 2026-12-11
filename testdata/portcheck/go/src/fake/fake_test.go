package fake

// Helper is a name of the tests.
func Helper() string { return Join("a", "b") + Repeat("c", lower()) }
