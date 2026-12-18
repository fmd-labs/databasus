# fmd-labs/databasus

Fork of [databasus/databasus](https://github.com/databasus/databasus) for the FMD Labs deployment
(`fmd-labs/services`, directory `databasus/`). Each release branch `fmd/vX.Y.Z` starts at the
upstream tag and carries only the patches below. Drop the fork as soon as an upstream release
contains an equivalent fix.

## Image

`Dockerfile.fork` takes the upstream release image (pinned by digest) and replaces only
`/app/main` with the backend built from this branch. Everything else, including `APP_VERSION`,
the verification agent binaries and the UI, is upstream's, so verification agents on the upstream
image of the same version keep working.

Release: push an annotated tag `vX.Y.Z-fork.N` on the branch. The `Fork image` workflow runs the
S3 provider unit tests, smoke-tests the image (healthy, reports the upstream version) and publishes
`ghcr.io/fmd-labs/databasus:X.Y.Z-fork.N` (linux/amd64; every FMD host is x86_64).

## Patches

### D01: S3 deletion on Cloudflare R2 (v3.81.0)

v3.81.0 (commit e0a4954, "Permanently remove all S3 versions of deleted backups") checks a bucket's
versioning before every deletion and treats it as unversioned only when `GET ?versioning` answers
cleanly (or the endpoint is Neon). R2 never does: it rejects the presigned request with
`400 InvalidArgument: Search param X-Amz-Algorithm is unsupported for bucket versioning`, refuses
it for bucket-scoped tokens (403), and answers `ListObjectVersions` with 501. Every deletion then
takes the version path and fails, so retention logs `backup_deletion_blocked` and the file deletion
worker retries forever with `S3 inspection unsupported`. The connection test also fails with
`versionId not implemented`, because R2 returns a version ID from `PutObject` but cannot read one.

The patch treats an HTTPS `*.r2.cloudflarestorage.com` endpoint (with TLS verification on) as never
versioned, which is true for R2, and reads the probe object by key there.

Verified with upstream's own real-bucket test (`TestNeonObjectStorage`, pointed at an R2 bucket
through the `TEST_NEON_S3_*` variables): v3.81.0 fails, the patch passes the full save, read,
delete and nothing-left cycle.

Upstream reports: #987 (Garage), #988 (Backblaze B2), #989 (R2).
