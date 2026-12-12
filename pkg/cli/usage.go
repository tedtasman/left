package cli

func usage(base string, entries Cli) string {
	output := ""
	for _, entry := range entries {
		output += base + " " + entry.Usage() + "\n"
	}
	return output
}
