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
              [_positionalArg_ifstat_13 "<value>"] [_positionalArg_ifstat_14
              <integer>]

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
      --_positionalArg_ifstat_13  seconds between updates, at least 0.1
                                  (delay[/first delay]). Default: 1. Default: 
      --_positionalArg_ifstat_14  number of updates before exiting. Default:
                                  until interrupted. Default: 0
```

By default it monitors the non-loopback interfaces that are up. Use `-a` for
every interface, `-l` to add loopback, or `-i eth0,wlan0` to pick them.
`-j` prints one JSON object per interface and sample instead of the table.
