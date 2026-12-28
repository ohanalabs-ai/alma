# Planeo Alma downloads

Original workspace ZIPs preserved for offline verification. Use the individual links to get the exact files. GitHub’s green Code button generates a different archive of the branch.

| Original ZIP | Size | Purpose |
| --- | ---: | --- |
| [Planeo-Alma-Desktop-fixed.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma-Desktop-fixed.zip) | 43,368,962 B | Recommended desktop source, with launch progress and the socket path fix. Commit 560e679b8. |
| [Planeo-Alma-Desktop.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma-Desktop.zip) | 43,368,962 B | Same bytes as the fixed desktop ZIP, retained under both original names. |
| Planeo-Alma.zip (three parts below) | 136,070,761 B | Earlier full fork snapshot at 2741853. This predates the desktop launcher fix. |
| [Planeo-Labs.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Labs.zip) | 2,065,844 B | Operator experiments, kind manifests, transport, receipts and evaluation scripts. |
| [Planeo-Remote-Skill.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Remote-Skill.zip) | 3,851 B | Small remote skill client handoff. |
| [Planeo-Review.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Review.zip) | 31,232,150 B | Decision lab with the three trials, screenshots, customer interviews, Herdr and Archify. |

[Full ZIP checksums](SHA256SUMS) · [Archive inventory](inventory.json)

Clone into a new folder with `git clone --depth 1 --single-branch -b planeo/downloads https://github.com/ohanalabs-ai/alma.git alma-downloads`. Enter that directory.

### Restoring the earlier 130 MiB full ZIP

GitHub's regular file limit is 100 MiB. This public fork cannot accept new Git LFS objects. The full ZIP is stored here as three consecutive byte ranges with no recompression. Download [part 01](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma.zip.part01), [part 02](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma.zip.part02) and [part 03](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma.zip.part03), or clone this branch. Run the following in a new folder with the files and the checksum lists. The two desktop ZIPs are independent, complete downloads.

```bash
shasum -a 256 -c PARTS.sha256
cat Planeo-Alma.zip.part01 Planeo-Alma.zip.part02 Planeo-Alma.zip.part03 > Planeo-Alma.zip
shasum -a 256 -c Planeo-Alma.sha256
```

Verify the complete set in this branch with `shasum -a 256 -c SHA256SUMS`. Keep ZIPs intact during verification. Extract different versions into separate directories.

# Planeo Alma desktop pilot

**[Download Planeo-Alma-Desktop-fixed.zip](https://github.com/ohanalabs-ai/alma/raw/refs/heads/planeo/downloads/Planeo-Alma-Desktop-fixed.zip)** · [SHA-256 checksum](Planeo-Alma-Desktop-fixed.sha256) · [Setup guide](https://github.com/ohanalabs-ai/alma/blob/560e679b8c5f6ce003a8a85b1671fd78c214596f/planeo/README.md)

This branch contains the desktop source bundle for [Alma PR #1](https://github.com/ohanalabs-ai/alma/pull/1). The ZIP contains `desktop-native/`, `planeo/` and `LICENSE` from [560e679b8](https://github.com/ohanalabs-ai/alma/commit/560e679b8c5f6ce003a8a85b1671fd78c214596f). It requires a local build. The package was tested on Linux. macOS is unverified.

To retrieve the files with Git, use a new folder.

```bash
git clone --single-branch --depth 1 --branch planeo/downloads https://github.com/ohanalabs-ai/alma.git planeo-alma-download
cd planeo-alma-download
shasum -a 256 -c Planeo-Alma-Desktop-fixed.sha256
unzip Planeo-Alma-Desktop-fixed.zip
cd Planeo-Alma-Desktop
```

Read `planeo/README.md` for the prerequisites. Use a disposable account without production credentials. After installing the prerequisites, run the check and then open the desktop.

```bash
bash planeo/start.sh --check
bash planeo/start.sh
```

The check creates or resumes the local pilot, builds the desktop and verifies the Herdr terminals. The second command stays in the foreground until the desktop closes.
