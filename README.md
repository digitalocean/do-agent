# DigitalOcean Agent

[![Go Report Card](https://goreportcard.com/badge/github.com/digitalocean/do-agent)](https://goreportcard.com/report/github.com/digitalocean/do-agent)
[![Coverage Status](https://coveralls.io/repos/github/digitalocean/do-agent/badge.svg?branch=master)](https://coveralls.io/github/digitalocean/do-agent?branch=master)

## Overview
do-agent enables droplet metrics to be gathered and sent to DigitalOcean to provide resource usage graphs and alerting. 

DO Agent currently supports:
- Ubuntu (oldest [End Of Standard Support](https://wiki.ubuntu.com/Releases) LTS release and later)
- Debian ([oldest supported](https://wiki.debian.org/LTS) LTS release and later)
- Fedora 27+
- CentOS 6+
- Docker (see below)

# Not officially supported
- CloudLinux 6+

Note:

Although, we only officially support these distros and versions, do-agent works on most Linux distributions. Feel free to run it wherever you are successful, but any issues you encounter will not have official support from DigitalOcean

### Special Note For SELinux Users

The do-agent install script sets the `nis_enabled` flag to 1. Without this setting the do-agent cannot reach the network to perform authentication or send metrics to DigitalOcean backend servers. If you reverse this action, or install the do-agent on a machine manually you will need to run `setsebool -P nis_enabled 1 && systemctl daemon-reexec` otherwise the do-agent will not operate.

## Installation

To install the do-agent on new Droplets simply select the Monitoring checkbox on the Droplet create screen to get the latest stable version of do-agent. Use your OS package manager (yum/dnf/apt-get) to update and manage do-agent.

## Installing via package managers

```bash
curl -sSL https://repos.insights.digitalocean.com/install.sh | sudo bash
# or wget
wget -qO- https://repos.insights.digitalocean.com/install.sh | sudo bash
```

If you prefer to inspect the script first:

```bash
curl -L -o ./install.sh https://repos.insights.digitalocean.com/install.sh
# inspect the file
less ./install.sh
# execute the file
sudo ./install.sh
```

## Development

### Requirements

- [go](https://golang.org/dl/) 1.11 or later
- [GNU Make](https://www.gnu.org/software/make/)
- Docker

```
git clone git@github.com:digitalocean/do-agent.git
cd do-agent

### build the project
make

### add dependencies
# first make sure you have the appropriate flags set to use go modules
# We recommend using https://github.com/direnv/direnv to automatically set
# these from the .envrc file in this project or you can manually set them
export GO111MODULE=on GOFLAGS=-mod=vendor

# then add your imports to any go file and run
go mod vendor
```

### Uninstall

do-agent can be uninstalled with your distribution's package manager

`apt-get remove do-agent` for Debian based distros

`yum remove do-agent` for RHEL based distros


### Run as a Docker container

You can optionally run do-agent as a docker container. In order to do so
you need to mount the host directory `/proc` to `/host/proc`.

For example:

```
docker run \
        -v /proc:/host/proc:ro \
        -v /sys:/host/sys:ro \
        digitalocean/do-agent:stable
```

## Packaging integrity metric (`sonar_conffile_modified`)

On Debian/Ubuntu (dpkg) installs, the agent compares
`/etc/systemd/system/do-agent.service` to the checksum recorded in
`/var/lib/dpkg/info/do-agent.md5sums` and reports:

| Metric | Labels | Values |
| --- | --- | --- |
| `sonar_conffile_modified` | `path=/etc/systemd/system/do-agent.service` | `0` = matches package, `1` = modified |

A mismatch also logs: `unit does not match the packaged checksum`.

If the dpkg checksum database exists but does not list the unit, the agent
logs `conffile checksum check unavailable` once and omits the metric. This
normally means packaging stopped recording the conffile, so the check must
not fail silently.

No file contents or checksums are emitted — only the gauge above.

**Non-dpkg installs (rpm / source):** the metric is omitted. The 3.18.17 rpm
payload was already root-owned, so rpm hosts are lower priority for residual
detection, and verifying via `rpm -V` would add a process dependency
without changing the agent’s privilege requirements. Both the unit and the
md5sums file are world-readable, so the check needs no extra privileges on
dpkg hosts.

This metric is internal agent telemetry (Wharf / Sonar). It is not a
customer-facing Insights product metric and does not require an
insights-registry allowlist entry.

## Report an Issue
Feel free to [open an issue](https://github.com/digitalocean/do-agent/issues/new)
if one does not [already exist](https://github.com/digitalocean/do-agent/issues)
