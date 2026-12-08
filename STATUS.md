# What protocol does

Status as of 2026-12-08: **in development**, at protocol 2259 (Minecraft 1.26.70).

## What works

- Every packet, the reader and writer for every protocol type, NBT and connections over Helix
  raknet and nethernet.
- `login` turns client data into the skin other players are sent.
- `auth` verifies login tokens the way BDS 1.26.60 does, with the clock corrected from Microsoft's
  servers.
- NBT compounds are written with sorted keys, as BDS writes them.
- Writes to one connection run one at a time, outgoing hooks and version conversion included, so
  they are safe from any goroutine. An outgoing hook must not write to its own connection.

## What is left

- **1.26.70 packets are not fully verified.** The new and changed packets match the 1.26.70.3
  protocol docs, but have not yet been sent to BDS 1.26.70 to check that it reads every type,
  enum value and variant. Not yet checked at all: the `concurrentmusic` audio content type and the
  music playback state names. New packets: Chat, ServerboundRequestOnlineMusicPlayback,
  ClientboundOnlineMusicPlaybackResponse, PlayerToggleArmorVisibilityRequest,
  ClientboundMusicPlaybackFailure, VirtualContainerOpen, VirtualContainerClose. Changed: the
  data store packets, PlaySound, ResourcePackStack, CommandBlockUpdate, CommandOutput,
  NetworkSettings, StructureBlockUpdate, StartGame, Transfer, Text, attribute layer sync and the
  passenger-of-block entity link.
- **Multi-version support:** the `version` package has the interface; the adapters for older
  versions live in their own repo.
- **The API is not stable yet.** Names and behaviour may still change between commits.
