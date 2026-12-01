# Push-to-talk voice

Trellis carries push-to-talk voice in talk groups across the mesh. An
operator talks and listens with a headset on the node, or with the
console in a browser.

Push-to-talk voice is a preview. It is tested in the lab, and not yet in
the field with headsets on nodes.

## Availability

Voice is part of the `trellis` package on arm64 and amd64. It is not yet
available on armhf. Voice is off until it is turned on for the node.

Voice uses `libopus0` and `libasound2t64` (`libasound2` on older
releases). The `trellis` package recommends both packages, so
`trellis-deploy` and `apt install` install them. On a node upgraded with
`meshctl upgrade` without network access, install them before voice is
turned on. The node reports them when they are missing.

A node that had the separate `trellis-voice` package of earlier builds
loses that package at the upgrade. The `trellis` package replaces it.

## Turning voice on

**Requirements:**

- A USB audio adapter with a headset, for example an OpenVLM or another
  CM108 adapter. See [Audio adapters](#audio-adapters).
- At least one talk group in the mesh profile. See
  [Talk groups](#talk-groups).

**Procedure:**

1. Connect the audio adapter to the node.
2. Open the **Voice** page.
3. In the **This node** panel, turn on **Voice**.
4. Under **Channel A**, select the **Talk group**, the **Ear** and the
   **Volume**.
5. Optional: to use a second talk group, set **Channel B** in the same
   way.
6. Check **Audio device** and **PTT (channel A)**. **Automatic** selects
   the adapter and its PTT.
7. Select **Review and save**. If the review opens, select **Apply**.
8. In the **Headset** panel, select **Tone, channel A** to check the
   earpiece.
9. Select **Mic monitor (10 s)** to check the microphone. Nothing is
   transmitted.
10. Select **Check channel A**, hold the PTT, speak, and release the PTT.

    The panel plays back the audio that would have been transmitted. It
    shows the microphone level while keyed and at rest, and gives a
    verdict. Nothing is transmitted.

`meshctl voice` shows each talk group, the current talker, the packets
received and lost, and both channels of the node.

**Reset to defaults** in the **This node** panel resets the device, the
PTT, the volumes, the gain and the options. The voice switch and the talk
groups are kept. The reset applies when the settings are saved.

## Talk groups

The talk groups are part of the mesh profile, and are the same on all
nodes. A mesh can have up to 16 talk groups.

1. On the **Voice** page, in the **Talk groups** panel, select
   **Add a talk group**, and enter its name.
2. Optional: enter **Address and port**. Leave the field empty for the
   default.
3. Optional: turn on **Priority**.
4. Select **Review and send to all nodes**, then **Send to all nodes**.

In the mesh profile, the talk groups are written as follows:

```yaml
voice:
  groups:
    - {number: 1, name: Command}
    - {number: 2, name: Alpha}
    - {number: 3, name: Bravo, address: 239.73.80.3, port: 38805}  # the defaults
  bitrate: 32000          # Opus, bit/s (6000–128000)
```

A talk group is a multicast address and port. The default address of
group `n` is `239.73.80.n`. Its default port is `38799 + 2n`: 38801,
38803 and so on. RTCP uses the next port.

To talk with the ATAK Voice plugin, set the multicast channel of the
plugin to the address and port of the group, with the protocol RTP.

While a priority group is active, every other group is 12 dB quieter. A
transmission on a priority group starts with the override tone, three
short beeps.

## Node settings

The voice settings of each node are on the **Voice** page, and in
[node.yaml](config-files.md):

```yaml
voice:
  enable: true
  device: auto            # or usb:0d8c:0012@1-1.3, onboard:<ALSA card id>
  ptt: auto               # or none, vox, button, cm108:<pin 1–4>, serial:<tty>:<cts|dsr|dcd>, gpio:<chip>:<line>
  channels:
    a: {group: 1, ear: left, volume: 80}
    b: {group: 2, ear: right, volume: 80}
  listen: [3]             # heard in both ears, at listen_volume (default 60)
  tones: true
```

`listen` lists talk groups that the node receives only, in both ears, at
a reduced level. On the **Voice** page, this is **Monitor**. A group that
is already on a channel is not heard twice.

### Audio device

- `auto` selects an OpenVLM first, then any CM108 adapter with its HID
  interface, then any USB audio device that records, then onboard audio.
- A device is named by its USB vendor, product and port, or by its ALSA
  card ID. It is never named by its card number.
- `meshctl voice` and the log of the voice service show the device in
  use.

### PTT

The PTT of channel A is `voice.ptt`:

| Value | PTT |
|---|---|
| `auto` | The PTT of an OpenVLM (GPIO3, pressed = high) and its volume buttons. Otherwise, the headset button of the adapter. |
| `cm108:<pin>` | A button between that GPIO pin of a CM108 adapter and 3.3 V. |
| `serial:ttyACM0:cts` | A modem status line of a USB serial port, asserted by a serial PTT cable. |
| `gpio:gpiochip0:17` | A button from that GPIO line to ground. The pull-up of the line is turned on. |
| `button` | The headset button of a plain USB audio adapter. `auto` selects it when the adapter has no CM108 pins. Its volume keys step the volume of the channel. |
| `vox` | Speech above -30 dBFS keys channel A. The key is held for 0.8 s after speech ends. A VOX transmission ends after 60 s. VOX keys again once the microphone has been quiet. VOX applies to `voice.ptt` only, not to a channel PTT. |
| `none` | No PTT. The node receives only. |

The voice service can open USB serial ports (`ttyUSB`, `ttyACM`). Another
serial port needs a `DeviceAllow=` line, added with
`systemctl edit trellis-voiced`. A serial cable that is plugged in again
is found again.

On Raspberry Pi OS, a GPIO PTT needs the voice service in the `gpio`
group. Run `sudo systemctl edit trellis-voiced`, and add
`SupplementaryGroups=gpio` under `[Service]`.

**PTT action** (`ptt_mode`) is `hold` (**Hold to talk**, the default) or
`toggle` (**Press to start, press to stop**). With `toggle`, a
transmission ends after 60 s.

### Two channels

The PTT of the node keys channel A. `channels.b.ptt` gives channel B a
PTT of its own, for example a second CM108 pin or a second line. When
`channels.b.device` names a second adapter, channel B also has its own
headset: its microphone, its earpiece, and the PTT and volume buttons of
that adapter. With two OpenVLMs, each adapter serves one channel. A mono
device, such as the single earpiece of an OpenVLM, plays both channels.

## PTT adapters and the microphone

A CM108 adapter with its PTT on a GPIO pin, such as an OpenVLM, reads the
PTT separately from the microphone. **Hold to talk** works with such an
adapter.

A phone-style PTT adapter, such as a 3.5 mm to Kenwood PTT adapter, keys
by shorting the microphone line, as the button of a phone headset does.
The adapter reports the press as Play/Pause. While the PTT is held, the
microphone is silent. Use such an adapter with
**Press to start, press to stop**, or with VOX.

The node detects this mismatch:

- A headset button PTT with **Hold to talk** is flagged in the review of
  the change, on the **Voice** page and on the **Alerts** page. The
  **Voice** page offers **Use press to start, press to stop** and
  **Use VOX**.
- When a headset button PTT with **Hold to talk** silences the
  microphone during a transmission, the node stops the transmission
  after about one second. The operator hears a low long-short-long tone,
  even with tones off. The **Alerts** and **Voice** pages give the
  reason.
- A PTT that is read separately from the microphone is never stopped in
  this way. This includes a CM108 pin, GPIO, serial and the browser
  console. A microphone that is as quiet at rest as when keyed is not
  stopped either.

## Audio

- **Levels.** At start, the voice service sets the mixer of the adapter.
  Outputs go to 0 dB. The microphone is raised to 0 dB if it is lower.
  Any path that plays the microphone into the earpiece is turned off, and
  so is the automatic gain of the adapter. Unknown controls are not
  changed. The **Headset** panel lists the settings applied.
- **Automatic microphone gain** (`mic_agc`, on by default) brings speech
  to about -18 dBFS, with up to +30 dB of gain. It matches speaker-mics
  to headsets. `mic_gain` adds a fixed gain before it.
- **FEC.** Opus in-band forward error correction follows the measured
  loss, from 10 % on a clean mesh up to 40 %.
- **Busy.** A group that carried a packet in the last 250 ms refuses the
  PTT, with the busy tone. Release the PTT and press it again.
- **Tones** are played locally only: PTT granted (two beeps), PTT
  released, busy and volume.

## A radio bridged into a talk group

A land mobile radio can be bridged into a talk group (RoIP).

1. Connect the speaker and microphone of the radio to the audio of the
   node.
2. Connect the carrier-sense output of the radio to the PTT input of the
   channel.
3. Connect the PTT of the radio to an output of the node: a CM108 pin,
   a serial control line or a GPIO line.
4. On the **Voice** page, under the channel, enter the output in
   **Radio key** (`channels.a.key`): `cm108:<pin>`,
   `serial:<tty>:<rts|dtr>` or `gpio:<chip>:<line>`.
5. Select **Review and save**. If the review opens, select **Apply**.

Audio received by the radio is transmitted on the group. Audio on the
group keys the radio, with a hang time of 0.3 s. The radio key is
released after 3 minutes of continuous audio, until the group is idle.

## Console

The console (**Voice** page → **Console**) monitors talk groups and
transmits from a browser, through the node. Any signed-in user can use
the console. The console requires voice to be on for the node
(`voice.enable`). It does not require a headset on the node.

1. Select **Start console**.
2. Select the talk groups to monitor. Each group has its own volume, pan
   and mute.
3. In **Talk on**, select the group to transmit on.
4. Hold the **Hold to talk** button, or hold Space or Enter on it, and
   speak.

The browser asks for microphone permission on the first transmission.
The console requires HTTPS. Accept the certificate of the node once. A
press that is released during the permission prompt keys nothing.

The rules of a headset apply. A busy group refuses the PTT with three
tones, and a transmission stops after 60 s. Monitored audio is muted
while the console transmits. The PTT releases when the button is
released, when the page loses focus, or when the page is hidden. The
console is identified as `CALLSIGN/CONSOLE-NAME`.

### All call

The second button of the console, **Hold for all call**, transmits on all
talk groups at once, with priority. All call is not refused on a busy
group.

- Trellis nodes switch to all call at once, mark it `ALL CALL`, sound the
  override tone and lower the other groups. When all call ends, they
  return to the previous talker.
- Other RTP receivers, such as the ATAK Voice plugin, mix both streams on
  a busy group.
- While all call is active, the mesh carries one stream for each group.
  All call stops after 60 s.

### Browsers

Any current browser works: Firefox, Chrome,
Edge, Safari and mobile browsers. Each monitored group uses about
256 kbit/s between the node and the browser while it is active, on the
client AP or the LAN.

## Audio adapters

OpenVLM and other CM108 adapters are supported. Other adapters and
onboard jacks can lack features. The **Voice** page flags devices without
a microphone or a PTT.

Adapters can be plugged in and removed while the node runs. The voice
service detects the change within about one second, and restarts audio.
No configuration is needed.

The onboard 3.5 mm jack of some boards has no microphone input and no
button detection, or carries line out and video. Such a jack can only
receive. The **Voice** page flags it, and the **Alerts** page lists nodes
whose device has no PTT. A USB audio adapter provides both.
