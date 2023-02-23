package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
    "time"
    "syscall"
    "strconv"
    "strings"
    "os/signal"
    "encoding/json"
    "github.com/inhies/go-bytesize"
    "github.com/akamensky/argparse"
)

var DEBUG = false

type Bytes struct {
    Received uint64 `json:"received"`
    Transmitted uint64 `json:"transmitted"`
}

type Bitrate struct {
    Received string `json:"received"`
    Transmitted string `json:"transmitted"`
}

type Interface struct {
    Timestamp string `json:"timestamp"`
    Name string `json:"name"`
    Bytes Bytes `json:"bytes"`
    Bitrate Bitrate `json:"bitrate"`
}

func strsignal(sig os.Signal) string {
    name := map[int]string {
        1: "SIGHUP",
        2: "SIGINT",
        3: "SIGQUIT",
        4: "SIGILL",
        5: "SIGTRAP",
        6: "SIGABRT",
        7: "SIGBUS",
        8: "SIGFPE",
        9: "SIGKILL",
        10: "SIGUSR1",
        11: "SIGSEGV",
        12: "SIGUSR2",
        13: "SIGPIPE",
        14: "SIGALRM",
        15: "SIGTERM",
        16: "SIGSTKFLT",
        17: "SIGCHLD",
        18: "SIGCONT",
        19: "SIGSTOP",
        20: "SIGTSTP",
        21: "SIGTTIN",
        22: "SIGTTOU",
        23: "SIGURG",
        24: "SIGXCPU",
        25: "SIGXFSZ",
        26: "SIGVTALRM",
        27: "SIGPROF",
        28: "SIGWINCH",
        29: "SIGIO",
        30: "SIGPWR",
        31: "SIGSYS",
        34: "SIGRTMIN",
        35: "SIGRTMIN+1",
        36: "SIGRTMIN+2",
        37: "SIGRTMIN+3",
        38: "SIGRTMIN+4",
        39: "SIGRTMIN+5",
        40: "SIGRTMIN+6",
        41: "SIGRTMIN+7",
        42: "SIGRTMIN+8",
        43: "SIGRTMIN+9",
        44: "SIGRTMIN+10",
        45: "SIGRTMIN+11",
        46: "SIGRTMIN+12",
        47: "SIGRTMIN+13",
        48: "SIGRTMIN+14",
        49: "SIGRTMIN+15",
        50: "SIGRTMAX-14",
        51: "SIGRTMAX-13",
        52: "SIGRTMAX-12",
        53: "SIGRTMAX-11",
        54: "SIGRTMAX-10",
        55: "SIGRTMAX-9",
        56: "SIGRTMAX-8",
        57: "SIGRTMAX-7",
        58: "SIGRTMAX-6",
        59: "SIGRTMAX-5",
        60: "SIGRTMAX-4",
        61: "SIGRTMAX-3",
        62: "SIGRTMAX-2",
        63: "SIGRTMAX-1",
        64: "SIGRTMAX",
    }
    num, _ := strconv.Atoi(fmt.Sprintf("%d", sig))

    if num < 1 || num > 64 {
        log.Printf("Received a bad signal number: %d\n", num)
        return "BADSIGNUM"
    }

    return name[num]
}

func debug(format string, a ...interface{}) {
    msg := fmt.Sprintf(format, a...)

    if DEBUG {
        log.Println(msg)
    }
}

func pprint(bytes uint64, delay float64) string {
	return fmt.Sprintf("%s/s", bytesize.New(float64(bytes) / delay))
}

func parse(line string) Interface {
    iface := Interface{}

    text := strings.Split(line, ":")
    iface.Name = strings.TrimSpace(text[0])
    stats := strings.Fields(text[1])
    iface.Bytes.Received, _ = strconv.ParseUint(stats[0], 10, 64)
    iface.Bytes.Transmitted, _ = strconv.ParseUint(stats[8], 10, 64)

    return iface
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
            device := parse(line)
            ifaces = append(ifaces, device)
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

func monitorNetDev(delay float64, interfaces []string, jsonf bool, stop chan struct{},
    stopped chan struct{}) {
    ticker := time.NewTicker(time.Duration(int64(delay * 1000)) * time.Millisecond)
    ifaces := []Interface{}
    filter := false
    newline := false
    if (len(interfaces) > 0) {
        filter = true
        for _, i := range interfaces {
            iface := Interface{
                Name: i,
                Bytes: Bytes{},
            }
            ifaces = append(ifaces, iface)
        }
    }

    for {
        select {
            case <-stop:
                debug("Stopping net ifaces monitoring")
                close(stopped)
                return
            case <-ticker.C:
                debug("Getting net ifaces metrics")
                timestamp := time.Now().Format(time.RFC850)
                update := readFile()
                if (len(ifaces) > 0) && !jsonf {
                    fmt.Printf("%-30s %-20s %-10s %-10s\n", timestamp, "Interface", "IN", "OUT")
                }
                for _, i := range update {
                    debug("%+v", i)
                    c := contains(ifaces, i)
                    if (c == -1) {
                        if !filter {
                            ifaces = append(ifaces, i)
                        }
                    } else {
                        ifaces[c].Timestamp = timestamp
                        ifaces[c].Bitrate.Received =
                            pprint(i.Bytes.Received - ifaces[c].Bytes.Received, delay)
                        ifaces[c].Bitrate.Transmitted =
                            pprint(i.Bytes.Transmitted - ifaces[c].Bytes.Transmitted, delay)
                        if jsonf {
                            b, _ := json.Marshal(ifaces[c])
                            fmt.Printf("%s\n", string(b))
                        } else {
                            fmt.Printf("%-30s %-20s %-10s %-10s\n",
                                "",
                                ifaces[c].Name,
                                ifaces[c].Bitrate.Received,
                                ifaces[c].Bitrate.Transmitted,
                            )
                        }
                        ifaces[c].Bytes.Received = i.Bytes.Received
                        ifaces[c].Bytes.Transmitted = i.Bytes.Transmitted
                        newline = true
                    }
                }
                if newline && !jsonf {
                    fmt.Println()
                    newline = false
                }
        }
    }
}

func main() {
    parser := argparse.NewParser("ifstat", "A small tool to report interface activity")
    d := parser.Float("d", "delay", &argparse.Options{
        Help: "delay between updates in seconds",
        Default: 1.0,
    })
    v := parser.Flag("v", "verbose", &argparse.Options{
        Help: "turn debug messages on",
        Default: false,
    })
    i := parser.StringList("i", "interfaces", &argparse.Options{
        Help: "Specify the list of interfaces to monitor, add interface by repeating the flag." +
            " e.g: --iterface iface0 --interface iface1 -i iface2",
    })
    j := parser.Flag("j", "json", &argparse.Options{
        Help: "output in json format",
        Default: false,
    })
    err := parser.Parse(os.Args)
	if err != nil {
		fmt.Print(parser.Usage(err))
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
    debug("Received signal %s\n", strsignal(sig))
    close(stop)

    <-stopped
    debug("Stopped")
}
