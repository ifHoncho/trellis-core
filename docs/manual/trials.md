# Trying a new driver, firmware or board file

A faulty driver, firmware or board configuration file can disable a
node. `meshctl trial` installs new files with automatic recovery. If the
radios of the driver are not healthy with the new files, the node
restores the previous files.

## Starting a trial

Run `meshctl trial begin` on the node, with a name for the trial and each
file to replace:

```sh
sudo meshctl trial begin halow-bcf --kind bcf --version "27 dBm" --module morse \
     --file /lib/firmware/morse/bcf_board.bin=./bcf_27dbm.bin
```

1. The node backs up the files to be replaced, and records the trial.
2. The node installs the new files, and reloads the module. With
   `--reboot`, the module is not reloaded, and loads at the next boot.
3. The node confirms the trial after 5 minutes of continuous health on
   the radios of that driver.

   Healthy means that the radios are present, the mesh is up on their
   links, and a peer is restored if one existed when the trial began.
   Ignored radios are not checked.

## Automatic revert

The node reverts the trial in these cases:

- The radios are not healthy 15 minutes after the new files load. With
  `--reboot`, the time counts from that boot.
- The radios were healthy, and then are not healthy for 5 minutes.

After a restart of the Trellis service (`trellis-meshd`), the trial runs
for at least 5 minutes from the restart.

A reboot while the trial is pending restores the previous files at the
next boot, before any driver loads (`trellis-trial.service`). The trial
is then locked out. The same files are refused until
`sudo meshctl trial rearm NAME` is run.

Only one open trial is allowed for each file. A trial of a file that
another pending or armed trial replaces is refused.

## Managing trials

| Command | Function |
|---|---|
| `meshctl trial` | Lists the trials. |
| `sudo meshctl trial confirm NAME` | Confirms the trial now. |
| `sudo meshctl trial revert NAME` | Restores the previous files, also after confirmation. |
| `sudo meshctl trial rearm NAME` | Allows reverted files to be tried again. |

Settings → System → **Driver trials** and `meshctl status` show the
trials. A revert raises an alert.

## Limits

- The boot hook requires the state directory on the root filesystem.
- Modules that the initramfs loads are loaded before the boot hook runs.
  The boot hook cannot restore the files of such a module before it
  loads.
