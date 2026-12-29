# ADR-0011: Give public read access to course covers only

- **Status:** Accepted
- **Date:** 27.12.2026
- **Related:** [ADR-0005](0005-object-storage-for-files.md), [ADR-0010](0010-rustfs-for-object-storage.md)

## Context

ADR-0005 and ADR-0010 keep files in S3-compatible object storage, and `platform/storage` issues temporary download links after an access check. ADR-0010 left open how links reach the browser: inside Docker the API reaches the storage at `http://storage:9000`, while the browser reaches it at another address, for example `http://localhost:9000`.

Course covers are different from the other files. They are shown to guests in the catalog and on course pages (FR-CAT-01, FR-CAT-05), so there is no access check to make. Temporary links would have two drawbacks for them:

- a temporary link changes in every response, so the browser cannot cache the image and downloads every cover again on every catalog page;
- a temporary link expires, so a page left open loses its images.

Lesson attachments and certificates belong to enrolled students and to their owners, so they need the access check.

Options:

| Option | For | Against |
|---|---|---|
| Temporary links for all files, covers included | One rule for all files | Covers are not cached and disappear from pages left open |
| Public read access for the whole bucket | Simple | Attachments and certificates become readable by anyone who knows the key |
| Public read access for the folder `covers/` only, temporary links for everything else | Stable cover addresses that the browser caches; other files stay private | Two kinds of links; needs a bucket policy, which the storage server must support |
| The API serves covers itself | No bucket policy | Every image passes through the API |

## Decision

The bucket policy allows anyone to read objects under `covers/` (the action `s3:GetObject` on `<bucket>/covers/*`) and nothing else. Listing the bucket and reading any other object still need the access key. `platform/storage` creates the bucket and sets this policy when the API starts.

- Every uploaded cover gets a new random object key, for example `covers/3f2a9c….png`. The previous cover of the course is deleted after the new key is saved, so a replaced cover is not served any more and a cached old image is never shown under the new address.
- `cover_url` in the API is built from the variable `S3_PUBLIC_URL`, the address of the storage that the browser can reach, next to `S3_ENDPOINT`, the address used by the API inside Docker (ADR-0010). Without `S3_PUBLIC_URL`, `S3_ENDPOINT` is used.
- Lesson attachments and certificates are kept outside `covers/` and get temporary links after an access check, as in ADR-0005.

Support for bucket policies was checked on RustFS 1.0.7, the version pinned in `docker-compose.yml` (22.12.2026): without the policy a cover gives 403 to an anonymous request; with it the cover gives 200 while other objects and the bucket listing still give 403; temporary links keep working; the policy stays after a restart.

## Consequences

- Covers have stable addresses, are cached by the browser and are shown to guests without a token.
- Anyone who knows the address of a cover can open it. Covers are public content, so this is intended; the random key does not let anyone list or guess other files.
- A new storage server must support bucket policies. If it does not, covers fall back to temporary links, and this ADR is replaced.
- `.env.example` has the new variable `S3_PUBLIC_URL`. In a deployment it is the public address of the storage (or of a CDN in front of it).
