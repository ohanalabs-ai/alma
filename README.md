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
