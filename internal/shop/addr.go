package shop

// Addr returns the listen address for the given PORT value, defaulting to 9200.
func Addr(port string) string {
	if port == "" {
		port = "9200"
	}
	return ":" + port
}
