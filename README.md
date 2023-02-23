# ifstat

A tool to get network interfaces bandwith inspired by linux's ifstat

```sh
usage: ifstat [-h|--help] [-d|--delay <float>] [-v|--verbose] [-i|--interfaces
              "<value>" [-i|--interfaces "<value>" ...]]

              A small tool to report interface activity

Arguments:

  -h  --help        Print help information
  -d  --delay       delay between updates in seconds. Default: 1
  -v  --verbose     turn debug messages on. Default: false
  -i  --interfaces  Specify the list of interfaces to monitor, add interface by
                    repeating the flag. e.g: --iterface iface0 --interface
                    iface1 -i iface2
  -j  --json        output in json format. Default: false
```
