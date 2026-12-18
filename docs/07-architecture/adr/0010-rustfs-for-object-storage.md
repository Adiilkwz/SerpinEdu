# ADR-0010: Run RustFS as the S3-compatible object storage

- **Status:** Accepted
- **Date:** 17.12.2026
- **Supersedes:** [ADR-0005](0005-object-storage-for-files.md)

## Context

ADR-0005 decided to keep files (course covers, lesson attachments, PDF certificates) in S3-compatible object storage and to run MinIO as a container in the local environment. While the local environment was set up with Docker Compose (DIP-29), it turned out that MinIO can no longer be run this way: the open-source MinIO repository was archived in April 2026, its Community Edition is now distributed as source code only, and in September 2026 the `minio/minio` and `minio/mc` images were removed from Docker Hub. `docker compose up` cannot start MinIO from an official image.

The application code does not use the storage yet; the `platform/storage` component will talk to it only through the S3 API. So only the server that runs in Docker Compose has to be chosen again. The options were compared by licence, maintenance, setup as one container, and the risk of losing the image again.

| Option | Licence | For | Against |
|---|---|---|---|
| Chainguard build of MinIO | AGPLv3 | The same MinIO | The free plan gives only the `latest` tag, so the version cannot be pinned |
| SILO, a community fork of MinIO | AGPLv3 | Drop-in replacement with the same `MINIO_*` settings | Small project kept by one person; its author warns that it may be removed after a trademark complaint |
| SeaweedFS | Apache 2.0 | Mature; runs as one container | The S3 gateway accepts every request until identities are configured in a separate file; many security advisories in 2026 |
| Garage | AGPLv3 | Light; has a single-node mode | No web console; keys and buckets are managed with its own command-line tool |
| RustFS | Apache 2.0 | Actively developed, stable since version 1.0.0 (September 2026); one container with a web console; access keys are set with environment variables | Young project with many security advisories in 2026 |
| Leave the object storage out for now | — | Nothing to set up | ADR-0005 and NFR-POR-02 are not met; covers and certificates still need storage later |

## Decision

The rest of ADR-0005 stays: files are kept in S3-compatible object storage, the database stores only the object key of each file, and the `platform/storage` component uploads files and issues temporary download links after an access check.

In the local environment the object storage is RustFS. It runs as the `storage` service of `docker-compose.yml` with a pinned image version. The service has a neutral name, so another S3-compatible server can replace RustFS by changing the image.

## Consequences

- `docker compose up` starts the object storage: the S3 API on port 9000 and the RustFS console on port 9001.
- The `S3_*` variables in `.env.example` stay. `S3_ACCESS_KEY` and `S3_SECRET_KEY` are also the login of the RustFS console; the well-known default value `rustfsadmin` is not used.
- Inside Docker the API and the worker reach the storage at `http://storage:9000`. Temporary download links are opened by the browser, so they must use an address that the browser can reach (for example `http://localhost:9000`); this is settled together with `platform/storage`.
- The bucket (`S3_BUCKET`) is created by `platform/storage`, not by Docker Compose.
- RustFS is young, so its version is pinned in `docker-compose.yml` and updated on purpose after reading the release notes.
- The application uses only the S3 API, so the storage server can be replaced again without changes to the application code.
