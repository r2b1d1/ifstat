# ifstat

A tool to report network interface bandwidth, modelled on the Linux `ifstat`
(one column pair per interface, one row per sample). Linux only: it reads
`/proc/net/dev`.

```sh
ifstat [options] [delay[/first delay] [count]]
```

```
usage: ifstat [-h|--help] [-a|--all] [-l|--loopback] [-z|--hide-zero]
              [-n|--no-header] [-t|--timestamp] [-T|--total] [-b|--bits]
              [-q|--quiet] [-v|--version] [-i|--interfaces "<value>"
              [-i|--interfaces "<value>" ...]] [-j|--json] [--debug]
              [delay] [count]

              A small tool to report interface activity

Arguments:

  -h  --help                      Print help information
  -a  --all                       monitor all interfaces, including loopback
                                  and the ones that are down
  -l  --loopback                  also monitor loopback interfaces
  -z  --hide-zero                 hide interfaces whose counters are zero
  -n  --no-header                 do not repeat the header periodically
  -t  --timestamp                 add a timestamp at the beginning of each line
  -T  --total                     report the total bandwidth of all monitored
                                  interfaces
  -b  --bits                      report kbits/s instead of kbytes/s
  -q  --quiet                     quiet mode, warnings are not printed
  -v  --version                   display the version
  -i  --interfaces                interfaces to monitor, comma separated; the
                                  flag can be repeated
  -j  --json                      output in json format
      --debug                     turn debug messages on
      delay                       seconds between updates, at least 0.1
                                  (delay[/first delay]). Default: 1
      count                       number of updates before exiting, 0 means
                                  until interrupted. Default: 0
```

## Install

It is a single static binary with no runtime dependencies. Build it (Go 1.27
or newer) and copy it to the machine you want to inspect:

```sh
make amd64          # or arm / arm64: writes ifstat-linux-<arch>
scp ifstat-linux-amd64 host:/usr/local/bin/ifstat
```

Tagged releases (`v*`) carry prebuilt static binaries and a `SHA256SUMS` file.
Or with Go directly: `go install github.com/r2b1d1/ifstat@latest`.

To check a remote machine, run it over ssh once installed:

```sh
ssh host ifstat -T 1 10
```

## Notes

By default it monitors the non-loopback interfaces that are up. Use `-a` for
every interface, `-l` to add loopback, or `-i eth0,wlan0` to pick them.
`-j` prints one JSON object per interface and sample instead of the table.

Differences from the original `ifstat`: only the `/proc/net/dev` source is
supported (no SNMP or other drivers), interface names longer than 19
characters are truncated instead of widening the column, and `-j` (JSON) and
`--debug` are additions.

## License

MIT, see [LICENSE](LICENSE).
