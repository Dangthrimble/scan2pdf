# Backlog

Outstanding work and unresolved questions for scan2pdf. Order does not imply
priority. Current usage is in [docs/usage.md](docs/usage.md).

## PDF and encoding

- Further image-path work: stream compression instead of materialising full raw
  buffers, and reduce or parallelise the `--optimise` candidates. Profiles now
  show flate compression and PNG decoding dominating after the raster rewrite.
- Optionally embed original JPEG streams instead of decoding and re-encoding
  losslessly (called out under optional `--optimise` in [docs/usage.md](docs/usage.md)).
- Preserve 16-bit samples, transparency and colour profiles through the
  pipeline. The current writer composites onto white and stores 8-bit samples.

## Input and product scope

- Multi-page TIFF and BigTIFF remain out of scope unless separately designed;
  one image file equals one PDF page.
- Automatic removal of dark scanner edges, shadows or neighbouring pages stays
  out of scope; crop those manually before conversion.
