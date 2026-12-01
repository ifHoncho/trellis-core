# Meridian Trellis

**An open-source tactical mesh radio system.** Each body-worn node gives
its user and team a self-forming, encrypted IP network, with ATAK support,
shared internet and a web UI that runs on a phone.

[Manual](https://ifhoncho.github.io/trellis-core/) · [Releases](https://github.com/ifHoncho/trellis-core/releases) · [Changelog](CHANGELOG.md)

![The node's overview page: the mesh map, nodes, internet, devices and radios](docs/images/overview.png)

## What it does

- **Forms by itself.** Power nodes on and they find each other, encrypt
  every link, and route across as many hops as it takes. No base station,
  no planning, no single point of failure.
- **Uses every radio a node has.** 2.4 GHz, 5 GHz, 6 GHz and Wi-Fi HaLow
  links run at the same time; traffic takes the fastest path to each node,
  and nodes with different radios still mesh with each other.
- **One network for everyone.** Phones and laptops join their own node's
  Wi-Fi (or plug in) and reach every other client on the mesh by address or
  by name. A client keeps its address when it moves to another node.
- **Built for ATAK.** Multicast situational awareness works across the mesh
  out of the box, and goes only to the nodes that have listeners, so it
  keeps airtime free as the team grows.
- **Shares the internet.** Any node with an uplink (a wired line, an LTE or
  satellite router) shares it with the whole mesh, automatically. When it
  fails, traffic moves to the next-best uplink within seconds.
- **Run from a browser.** Set a node up by scanning a QR code with a
  phone, then watch the mesh live, see link speeds and routes, share the
  Wi-Fi code and change settings. Every change says what it will interrupt
  before it is applied.
- **Your spectrum, your call.** Country rules by default, or unrestricted
  operation for operators who hold their own frequency authorization.

| | |
|---|---|
| ![A live map of the mesh with link speeds](docs/images/mesh.png) | ![The Wi-Fi join code on a phone](docs/images/phone-devices.png) |

## Get started

1. Check the boards and radios in [Supported hardware](https://ifhoncho.github.io/trellis-core/hardware.html).
2. Choose an installation method in
   [Installation overview](https://ifhoncho.github.io/trellis-core/install.html). Most installations use
   `trellis-deploy` from a computer. A board with a Trellis image, such
   as the Raspberry Pi CM4, is installed from the image.
3. Download the image or `trellis-deploy` from the newest
   [release](https://github.com/ifHoncho/trellis-core/releases), and
   follow the chapter for the method.
4. Connect phones and laptops as
   [Connecting clients](https://ifhoncho.github.io/trellis-core/clients.html) describes. For ATAK, see
   [ATAK on a Trellis mesh](https://ifhoncho.github.io/trellis-core/atak.html).

The [manual](https://ifhoncho.github.io/trellis-core/) also covers operation, configuration, maintenance and
troubleshooting. Its source is in [docs/manual/](docs/manual/).

## Status

Working on real hardware and in a 50-node lab: the mesh, the client
network, gateways and failover, multicast, the web UI, multiple links per
node, both regulatory modes, packages with upgrades that go back by
themselves when a node is not healthy afterwards, deploying to a set
of nodes from one machine, upgrading a whole mesh from one node, and
disk images for supported boards (the first is for the Raspberry Pi
CM4). Push-to-talk voice and linking sites over the internet are
previews in 0.3.0, tested in the lab. Wi-Fi HaLow is in progress; field
testing is next.

The current release is **0.3.0, an alpha** ([changes](CHANGELOG.md)).
What comes next is in the [roadmap](docs/roadmap.md).

## How it works

Nodes link with 802.11s and SAE, and route with batman-adv, so the whole
mesh is one flat IPv4 network: multicast, name lookup and client-to-client
traffic work across it with no gateway in the way. Every node answers as
the same gateway address for its own clients and forwards internet traffic
to whichever node has the best healthy uplink. A single Go daemon owns the
node's whole network state and keeps it in line with one declarative
configuration.

Trellis targets meshes of 1 to 50 nodes on Debian-family Linux and runs on
common single-board computers with standard Wi-Fi adapters.

## For developers

```sh
make            # bin/trellis (meshd, meshctl and webd in one binary)
make test       # unit tests
make ui-dev     # the web UI on http://127.0.0.1:8480 against demo data
make lab        # a 3-node mesh in network namespaces (needs batman-adv loaded)
make cross      # dist/ binaries for arm64, armv7 and amd64
make deb        # dist/deb/ packages for Debian, Ubuntu and Raspberry Pi OS
make docs       # the manual as a site in dist/docs
```

| Document | Content |
|---|---|
| [docs/architecture.md](docs/architecture.md) | Requirements, design, and the reasoning behind each decision |
| [docs/api.md](docs/api.md) | The HTTP/JSON API behind the web UI and `meshctl` |
| [docs/security.md](docs/security.md) | What Trellis protects, from whom, and what it does not protect yet |
| [docs/dev/](docs/dev/layout.md) | Code layout, building, testing |

## Licence

Copyright (C) 2026 Eunoia IT Solutions LLC.

Trellis is free software under the [GNU GPL v3.0 only](LICENSE). A commercial
licence is also available for products that cannot meet the GPL's terms; see
[LICENSING.md](LICENSING.md). "Meridian" and "Trellis" are trademarks and
are not covered by either licence.

Outside code contributions are not being accepted yet; bug reports and
hardware results are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).
