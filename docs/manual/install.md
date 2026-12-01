# Installation overview

A node runs Trellis on Debian, Ubuntu or Raspberry Pi OS. There are three
installation methods. The board of the node and the number of nodes
decide the method.

## Choosing a method

| Nodes | Method | Chapters, in order |
|---|---|---|
| A board that has a Trellis image, for example the Raspberry Pi Compute Module 4 (CM4) | Write the image to the storage of the board. Then set the node up from a phone. | 1. [Installing from an image](install-image.md)<br>2. [Setting a node up from a phone](setup-phone.md) |
| Any other supported board | Install from a computer with `trellis-deploy`. | [Installing with trellis-deploy](install-deploy.md) |
| One node, installed from its own shell | Install the packages on the node. Then set the node up from a phone. | 1. [Installing one node by hand](install-manual.md)<br>2. [Setting a node up from a phone](setup-phone.md) |

Most installations use `trellis-deploy`. The boards that have an image
are listed in [Images](install-image.md#images). The supported boards and
radios are listed in [Supported hardware](hardware.md).

Nodes installed by different methods can join the same mesh. Each node
needs the mesh profile of that mesh.

## Adding a node to a mesh

A new node joins an existing mesh with the mesh profile of that mesh.

- A node installed from an image or by hand imports the profile in the
  setup wizard, with **Join a mesh**. See
  [Setting a node up from a phone](setup-phone.md).
- `trellis-deploy` installs the profile file of the mesh. See
  [Adding nodes](install-deploy.md#adding-nodes).

## After installation

- To connect phones, laptops and other clients, see
  [Connecting clients](clients.md).
- To sign in to a node and read its pages, see [The web UI](web-ui.md).
- To add mesh links on other bands, see
  [Radios and mesh links](radios.md).
