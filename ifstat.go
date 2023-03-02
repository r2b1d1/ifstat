package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/akamensky/argparse"
	"github.com/inhies/go-bytesize"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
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

func debug(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)

	if DEBUG {
		log.Println(msg)
	}
}

func pprint(bytes uint64, delay float64) string {
	return fmt.Sprintf("%s/s", bytesize.New(float64(bytes)/delay))
}

// parse reads one interface line of /proc/net/dev. ok is false when the line
// is malformed.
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

// delta returns cur-prev, or 0 if the counter went backwards (wrap or reset).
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

// center pads s with spaces to width w, centred; longer names are truncated.
func center(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	left := (w - len(s)) / 2

	return strings.Repeat(" ", left) + s + strings.Repeat(" ", w-len(s)-left)
}

// printHeader prints the two header lines of the table output: interface
// names, then the column titles.
func printHeader(ifaces []Interface) {
	for _, i := range ifaces {
		fmt.Printf("%s ", center(i.Name, 19))
	}
	fmt.Println()
	for range ifaces {
		fmt.Printf("%9s %9s ", "KB/s in", "KB/s out")
	}
	fmt.Println()
}

// monitorNetDev samples /proc/net/dev every delay seconds and reports the
// rate of each interface. The interface set is fixed at start: the ones given
// with -i, or every interface present at that time.
func monitorNetDev(delay float64, interfaces []string, jsonf bool, stop chan struct{},
	stopped chan struct{}) {
	defer close(stopped)

	baseline := readFile()
	ifaces := []Interface{}
	if len(interfaces) == 0 {
		ifaces = baseline
	} else {
		for _, name := range interfaces {
			c := contains(baseline, Interface{Name: name})
			if c == -1 {
				log.Printf("ifstat: no such interface: %s", name)
				continue
			}
			ifaces = append(ifaces, baseline[c])
		}
	}
	if len(ifaces) == 0 {
		log.Print("ifstat: no interface to monitor")
		return
	}

	if !jsonf {
		printHeader(ifaces)
	}

	ticker := time.NewTicker(time.Duration(delay * float64(time.Second)))
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			debug("Stopping net ifaces monitoring")
			return
		case <-ticker.C:
			debug("Getting net ifaces metrics")
			timestamp := time.Now().Format(time.RFC850)
			update := readFile()
			for n := range ifaces {
				cur := &ifaces[n]
				c := contains(update, *cur)
				if c == -1 {
					// interface vanished: report zero traffic
					update = append(update, *cur)
					c = len(update) - 1
				}
				rx := delta(update[c].Bytes.Received, cur.Bytes.Received)
				tx := delta(update[c].Bytes.Transmitted, cur.Bytes.Transmitted)
				cur.Bytes = update[c].Bytes
				if jsonf {
					cur.Timestamp = timestamp
					cur.Bitrate.Received = pprint(rx, delay)
					cur.Bitrate.Transmitted = pprint(tx, delay)
					b, _ := json.Marshal(cur)
					fmt.Printf("%s\n", b)
				} else {
					fmt.Printf("%9.2f %9.2f ", float64(rx)/delay/1024, float64(tx)/delay/1024)
				}
			}
			if !jsonf {
				fmt.Println()
			}
		}
	}
}

func main() {
	parser := argparse.NewParser("ifstat", "A small tool to report interface activity")
	d := parser.Float("d", "delay", &argparse.Options{
		Help:    "delay between updates in seconds",
		Default: 1.0,
	})
	v := parser.Flag("v", "verbose", &argparse.Options{
		Help:    "turn debug messages on",
		Default: false,
	})
	i := parser.StringList("i", "interfaces", &argparse.Options{
		Help: "Specify the list of interfaces to monitor, add interface by repeating the flag." +
			" e.g: --interface iface0 --interface iface1 -i iface2",
	})
	j := parser.Flag("j", "json", &argparse.Options{
		Help:    "output in json format",
		Default: false,
	})
	err := parser.Parse(os.Args)
	if err != nil {
		fmt.Print(parser.Usage(err))
		os.Exit(1)
	}

	if *d <= 0 {
		fmt.Fprintln(os.Stderr, "ifstat: delay must be greater than 0")
		os.Exit(1)
	}

	if *v {
		DEBUG = true
	}

	quit := make(chan os.Signal, 1)
	defer close(quit)

	stop := make(chan struct{})

	stopped := make(chan struct{})

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go monitorNetDev(*d, *i, *j, stop, stopped)

	sig := <-quit
	debug("Received signal %s", sig)
	close(stop)

	<-stopped
	debug("Stopped")
}
