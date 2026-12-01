# Backlog

Outstanding work and unresolved questions for scan2pdf. Order does not imply
priority. Current usage is in [docs/usage.md](docs/usage.md).

## Active

- None currently. Image-path improvements and additional input formats are
  deferred until a concrete need appears.

## Deferred product work

- Embed original JPEG streams instead of decoding and re-encoding losslessly.
  Trimming and page placement constrain when this is possible, so it needs a
  separate design and size comparison.
- Preserve 16-bit samples, transparency and colour profiles through the
  pipeline. The current writer composites onto white and stores 8-bit samples.
- Stream compression instead of materialising full raw buffers. Parallel
  BestCompression candidate compression is implemented; flate compression and
  PNG decoding now dominate.
- Multi-page TIFF and BigTIFF remain out of scope unless separately designed;
  one image file equals one PDF page.
- Automatic removal of dark scanner edges, shadows or neighbouring pages stays
  out of scope; crop those manually before conversion.

## Decisions

- Compression-level screening was rejected: `--optimise` prioritises size, and
  screening can select a larger candidate than full BestCompression evaluation.
  Parallel BestCompression remains.
- Distribution stays as manual ZIP installs from numbered GitHub Releases.
  Dedicated installers and automatic updates are deferred.
- Signing and notarisation are deferred until distribution reaches non-technical
  users, a public release requirement appears, or Gatekeeper/SmartScreen friction
  becomes a support burden. Release checksums check integrity only.
- A download website is deferred while GitHub Releases and `INSTALL.md` are
  sufficient.
- No additional platforms are planned beyond the six configured targets:
  macOS Intel/Apple Silicon, Windows x64/ARM64 and Linux x64/ARM64.
