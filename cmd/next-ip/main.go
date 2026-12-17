package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	nextip "github.com/hoverkraft-tech/next-ip"
)

const usage = "next-ip [options] <address/prefix>"

const help = `Print the next IPv4 or IPv6 addresses within a subnet, one per line.

Usage
	` + usage + `

Examples
	next-ip 192.0.2.12/24
	next-ip --count 3 --step 2 --mask 192.0.2.12/24
	next-ip 2001:db8::ff/64

Options
	-c, --count N   Print N addresses (default 1)
	-s, --step N    Advance by N before each result (default 1)
	-m, --mask      Keep the prefix length
	-h, --help      Show this help
	--version       Print the installed version
`

func main() {
	status, err := run(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(status)
}

func run(args []string, stdout io.Writer) (int, error) {
	var count, step int
	var mask bool
	flags := flag.NewFlagSet("next-ip", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // Render help and parse errors on separate streams below.
	flags.IntVar(&count, "count", 1, "")
	flags.IntVar(&count, "c", 1, "")
	flags.IntVar(&step, "step", 1, "")
	flags.IntVar(&step, "s", 1, "")
	flags.BoolVar(&mask, "mask", false, "")
	flags.BoolVar(&mask, "m", false, "")
	showVersion := flags.Bool("version", false, "")

	err := flags.Parse(args)
	switch {
	case err == flag.ErrHelp:
		_, err = io.WriteString(stdout, help)
	case err != nil:
		return 2, fmt.Errorf("%w\nRun 'next-ip --help' for available options", err)
	case *showVersion:
		_, err = fmt.Fprintln(stdout, "next-ip", version())
	case flags.NArg() != 1:
		return 1, fmt.Errorf("place options before a single CIDR address\n%s", usage)
	default:
		err = printAddresses(stdout, flags.Arg(0), count, step, mask)
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

func printAddresses(stdout io.Writer, cidr string, count, step int, mask bool) error {
	ips, err := nextip.NextIPsWithStep(cidr, count, step)
	if err != nil {
		return err
	}

	var suffix string
	if mask {
		// NextIPsWithStep validated the prefix. Normalize leading zeros.
		_, prefix, _ := strings.Cut(cidr, "/")
		prefix = strings.TrimLeft(prefix, "0")
		if prefix == "" {
			prefix = "0"
		}
		suffix = "/" + prefix
	}
	for _, ip := range ips {
		if _, err := fmt.Fprintln(stdout, ip.String()+suffix); err != nil {
			return err
		}
	}
	return nil
}

func version() string {
	if build, ok := debug.ReadBuildInfo(); ok && build.Main.Version != "" {
		return build.Main.Version
	}
	return "(devel)"
}
