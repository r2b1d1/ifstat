package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/akamensky/argparse"
	"github.com/inhies/go-bytesize"
	"log"
	"net"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const (
	minDelay   = 0.1
	cellWidth  = 20
	headerEach = 22
)

var DEBUG = false

type Bytes struct {
	Received    uint64 `json:"received"`
	Transmitted uint64 `json:"transmitted"`
}

type Bitrate struct {
	Received    string `json:"received"`
	Transmitted string `json:"transmitted"`
}

type Interface struct {
	Timestamp string  `json:"timestamp"`
	Name      string  `json:"name"`
	Bytes     Bytes   `json:"bytes"`
	Bitrate   Bitrate `json:"bitrate"`
}

type config struct {
	delay      float64
	firstDelay float64
	count      int
	names      []string
	all        bool
	loopback   bool
	hideZero   bool
	noHeader   bool
	timestamp  bool
	total      bool
	bits       bool
	quiet      bool
	json       bool
}

type column struct {
	name string
	prev Bytes
	have bool
}

func debug(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)

	if DEBUG {
		log.Println(msg)
	}
}

func pprint(bytes uint64, delay float64) string {
	return fmt.Sprintf("%s/s", bytesize.New(float64(bytes)/delay))
}

func parse(line string) (iface Interface, ok bool) {
	name, rest, found := strings.Cut(line, ":")
	if !found {
		return iface, false
	}
	stats := strings.Fields(rest)
	if len(stats) < 9 {
		return iface, false
	}
	rx, err := strconv.ParseUint(stats[0], 10, 64)
	if err != nil {
		return iface, false
	}
	tx, err := strconv.ParseUint(stats[8], 10, 64)
	if err != nil {
		return iface, false
	}
	iface.Name = strings.TrimSpace(name)
	iface.Bytes.Received = rx
	iface.Bytes.Transmitted = tx

	return iface, true
}

func delta(cur, prev uint64) uint64 {
	if cur < prev {
		return 0
	}

	return cur - prev
}

func readFile() []Interface {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	ifaces := []Interface{}
	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		if count >= 2 {
			line := scanner.Text()
			if device, ok := parse(line); ok {
				ifaces = append(ifaces, device)
			} else {
				debug("Skipping malformed line: %q", line)
			}
		}
		count++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return ifaces
}

func contains(ifaces []Interface, iface Interface) int {
	for n, i := range ifaces {
		if i.Name == iface.Name {
			return n
		}
	}

	return -1
}

func splitNames(values []string) []string {
	names := []string{}
	for _, v := range values {
		var cur strings.Builder
		flush := func() {
			if cur.Len() > 0 {
				names = append(names, cur.String())
			}
			cur.Reset()
		}
		for i := 0; i < len(v); i++ {
			switch {
			case v[i] == '\\' && i+1 < len(v) && v[i+1] == ',':
				cur.WriteByte(',')
				i++
			case v[i] == ',':
				flush()
			default:
				cur.WriteByte(v[i])
			}
		}
		flush()
	}

	return names
}

func parseDelay(arg string) (delay, first float64, err error) {
	d, f, hasFirst := strings.Cut(arg, "/")
	if delay, err = strconv.ParseFloat(d, 64); err != nil || delay < minDelay {
		return 0, 0, fmt.Errorf("bad or too short delay '%s'", arg)
	}
	first = delay
	if hasFirst {
		if first, err = strconv.ParseFloat(f, 64); err != nil || first < minDelay {
			return 0, 0, fmt.Errorf("bad or too short delay '%s'", arg)
		}
	}

	return delay, first, nil
}

func selectNames(cfg config, present []Interface) []string {
	if len(cfg.names) > 0 {
		return cfg.names
	}
	flags := map[string]net.Flags{}
	if sys, err := net.Interfaces(); err == nil {
		for _, i := range sys {
			flags[i.Name] = i.Flags
		}
	}
	names := []string{}
	for _, i := range present {
		f := flags[i.Name]
		switch {
		case cfg.all:
		case f&net.FlagLoopback != 0:
			if !cfg.loopback {
				continue
			}
		case f&net.FlagUp == 0:
			continue
		}
		names = append(names, i.Name)
	}

	return names
}

func center(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	left := (w - len(s)) / 2

	return strings.Repeat(" ", left) + s + strings.Repeat(" ", w-len(s)-left)
}

// Without a timestamp column the two leading padding characters are dropped,
// as the original ifstat does.
func line(cfg config, prefix, body string) string {
	if cfg.timestamp {
		return prefix + body
	}

	return body[2:]
}

func printHeader(cfg config, cols []column) {
	unit := "KB/s"
	if cfg.bits {
		unit = "Kbps"
	}
	names, titles := "", ""
	add := func(name string) {
		names += center(name, cellWidth)
		titles += fmt.Sprintf("%10s%10s", unit+" in", unit+" out")
	}
	for _, c := range cols {
		add(c.name)
	}
	if cfg.total {
		add("Total")
	}
	if cfg.timestamp {
		fmt.Println("  Time   " + names[:len(names)-1])
		fmt.Println("HH:MM:SS" + titles)
	} else {
		fmt.Println(names[1 : len(names)-1])
		fmt.Println(titles[2:])
	}
}

func monitorNetDev(ctx context.Context, cfg config) {
	baseline := readFile()
	cols := []column{}
	for _, name := range selectNames(cfg, baseline) {
		c := column{name: name}
		if i := contains(baseline, Interface{Name: name}); i != -1 {
			if cfg.hideZero && len(cfg.names) == 0 && baseline[i].Bytes == (Bytes{}) {
				continue
			}
			c.prev, c.have = baseline[i].Bytes, true
		}
		cols = append(cols, c)
	}
	if len(cols) == 0 {
		if !cfg.quiet {
			log.Print("ifstat: no interface to monitor")
		}
		return
	}
	if !cfg.json {
		printHeader(cfg, cols)
	}

	unit := 1024.0
	if cfg.bits {
		unit = 1024.0 / 8
	}
	wait := cfg.firstDelay
	last := time.Now()
	for rows := 0; cfg.count == 0 || rows < cfg.count; rows++ {
		select {
		case <-ctx.Done():
			debug("Stopping net ifaces monitoring")
			return
		case <-time.After(time.Duration(wait * float64(time.Second))):
		}
		wait = cfg.delay
		now := time.Now()
		elapsed := now.Sub(last).Seconds()
		last = now

		debug("Getting net ifaces metrics")
		update := readFile()
		timestamp := now.Format(time.RFC850)
		var body strings.Builder
		var totalRx, totalTx uint64
		for n := range cols {
			c := &cols[n]
			cur := Interface{Name: c.name}
			present := false
			if i := contains(update, cur); i != -1 {
				cur, present = update[i], true
			}
			if !present || !c.have {
				body.WriteString(fmt.Sprintf("%10s%10s", "n/a", "n/a"))
			} else {
				rx := delta(cur.Bytes.Received, c.prev.Received)
				tx := delta(cur.Bytes.Transmitted, c.prev.Transmitted)
				totalRx += rx
				totalTx += tx
				if cfg.json {
					cur.Timestamp = timestamp
					cur.Bitrate.Received = pprint(rx, elapsed)
					cur.Bitrate.Transmitted = pprint(tx, elapsed)
					b, _ := json.Marshal(cur)
					fmt.Printf("%s\n", b)
				} else {
					body.WriteString(fmt.Sprintf("%10.2f%10.2f",
						float64(rx)/elapsed/unit, float64(tx)/elapsed/unit))
				}
			}
			c.prev, c.have = cur.Bytes, present
		}
		if cfg.json {
			continue
		}
		if cfg.total {
			body.WriteString(fmt.Sprintf("%10.2f%10.2f",
				float64(totalRx)/elapsed/unit, float64(totalTx)/elapsed/unit))
		}
		fmt.Println(line(cfg, now.Format("15:04:05"), body.String()))
		if !cfg.noHeader && (rows+1)%headerEach == 0 &&
			(cfg.count == 0 || rows+1 < cfg.count) {
			printHeader(cfg, cols)
		}
	}
}

var positionalName = regexp.MustCompile(`_positionalArg_ifstat_\d+`)

var positionalValue = regexp.MustCompile(`(delay|count)\s+("<value>"|<integer>)`)

// prettyUsage gives readable names to the two positional arguments, which
// argparse names after an internal counter.
func prettyUsage(text string) string {
	names := []string{"delay", "count"}
	seen := map[string]string{}
	text = positionalName.ReplaceAllStringFunc(text, func(m string) string {
		if _, ok := seen[m]; !ok {
			seen[m] = names[len(seen)%len(names)]
		}

		return seen[m]
	})
	text = positionalValue.ReplaceAllString(text, "$1")
	return strings.NewReplacer("--delay  ", fmt.Sprintf("%-28s", "delay"), "--count  ", fmt.Sprintf("%-28s", "count")).Replace(text)
}

func main() {
	parser := argparse.NewParser("ifstat", "A small tool to report interface activity")
	a := parser.Flag("a", "all", &argparse.Options{
		Help: "monitor all interfaces, including loopback and the ones that are down"})
	l := parser.Flag("l", "loopback", &argparse.Options{
		Help: "also monitor loopback interfaces"})
	z := parser.Flag("z", "hide-zero", &argparse.Options{
		Help: "hide interfaces whose counters are zero"})
	n := parser.Flag("n", "no-header", &argparse.Options{
		Help: "do not repeat the header periodically"})
	t := parser.Flag("t", "timestamp", &argparse.Options{
		Help: "add a timestamp at the beginning of each line"})
	tt := parser.Flag("T", "total", &argparse.Options{
		Help: "report the total bandwidth of all monitored interfaces"})
	b := parser.Flag("b", "bits", &argparse.Options{
		Help: "report kbits/s instead of kbytes/s"})
	q := parser.Flag("q", "quiet", &argparse.Options{
		Help: "quiet mode, warnings are not printed"})
	v := parser.Flag("v", "version", &argparse.Options{
		Help: "display the version"})
	i := parser.StringList("i", "interfaces", &argparse.Options{
		Help: "interfaces to monitor, comma separated; the flag can be repeated"})
	j := parser.Flag("j", "json", &argparse.Options{
		Help: "output in json format"})
	dbg := parser.Flag("", "debug", &argparse.Options{
		Help: "turn debug messages on"})
	delayArg := parser.StringPositional(&argparse.Options{
		Default: "1",
		Help:    "seconds between updates, at least 0.1 (delay[/first delay])"})
	countArg := parser.IntPositional(&argparse.Options{
		Default: 0,
		Help:    "number of updates before exiting, 0 means until interrupted"})
	parser.HelpFunc = func(c *argparse.Command, msg interface{}) string {
		return prettyUsage(c.Usage(msg))
	}
	if err := parser.Parse(os.Args); err != nil {
		fmt.Print(prettyUsage(parser.Usage(err)))
		os.Exit(1)
	}

	if *v {
		fmt.Printf("ifstat version %s\n", version)
		return
	}

	cfg := config{
		delay: 1, firstDelay: 1, count: *countArg, names: splitNames(*i),
		all: *a, loopback: *l, hideZero: *z, noHeader: *n, timestamp: *t,
		total: *tt, bits: *b, quiet: *q, json: *j,
	}
	if strings.HasPrefix(*delayArg, "-") {
		fmt.Fprintf(os.Stderr, "ifstat: unknown option '%s'\n", *delayArg)
		os.Exit(1)
	}
	var err error
	if cfg.delay, cfg.firstDelay, err = parseDelay(*delayArg); err != nil {
		fmt.Fprintf(os.Stderr, "ifstat: %v\n", err)
		os.Exit(1)
	}
	if cfg.count < 0 {
		fmt.Fprintln(os.Stderr, "ifstat: bad count")
		os.Exit(1)
	}
	DEBUG = *dbg

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	monitorNetDev(ctx, cfg)
	debug("Stopped")
}
