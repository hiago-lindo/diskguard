package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("diskguard", flag.ContinueOnError)
	flags.SetOutput(stderr)
	maxRaw := flags.String("max", "85", "usage percentage that triggers a failure")
	listPath := flags.String("list", "", "file with mount paths, one per line")
	quiet := flags.Bool("quiet", false, "print only mounts over the limit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: diskguard [flags] [mount ...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}

	maxPct, err := ParseMax(*maxRaw)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	paths := flags.Args()
	if *listPath != "" {
		file, err := os.Open(*listPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		defer file.Close()
		fromFile, err := ScanPaths(file)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		paths = append(paths, fromFile...)
	}
	if len(paths) == 0 {
		paths, err = ScanPaths(stdin)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if len(paths) == 0 {
		fmt.Fprintln(stderr, "no mount paths supplied")
		return 2
	}

	results := make([]Result, 0, len(paths))
	for _, path := range paths {
		usedPct, err := UsagePercent(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		results = append(results, Evaluate(path, usedPct, maxPct))
	}

	for _, result := range results {
		if *quiet && result.OK {
			continue
		}
		fmt.Fprintln(stdout, FormatResult(result))
	}
	return ExitCode(results)
}
