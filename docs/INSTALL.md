# Installing SportsAtlas

These downloads contain **made-up demo data only**, plus the sports guides. They are not signed
by a registered developer, so macOS and Windows will warn you before the first start. Only
continue if you downloaded the file from this project's GitHub releases page.

Unofficial fan project. Not affiliated with or endorsed by the University of Utah, the NCAA,
any conference, or ESPN.

## Check the download

Compare the file's SHA-256 with its line in `SHA256SUMS`. This shows the file arrived intact;
it does not prove who built it.

- macOS: `shasum -a 256 <file>`
- Linux: `sha256sum <file>`
- Windows (PowerShell): `Get-FileHash <file>`

## macOS

1. Unzip, then drag `SportsAtlas.app` to Applications.
2. Open it. macOS blocks it the first time.
3. Open System Settings, then Privacy & Security, scroll down and click **Open Anyway**.
4. In the prompt that appears, click **Open**.

Steps from [Apple's support page](https://support.apple.com/en-us/102445), read 2026-12-05.
Labels may differ between macOS versions.

## Windows

1. Unzip and run `SportsAtlas.exe`.
2. If a "Windows protected your PC" box appears, choose **More info**, then **Run anyway**.
   (These labels are from general experience, not checked against a Microsoft page.)

The app needs Microsoft's WebView2 runtime. If it is missing, the app says so and does not
download anything; install it from Microsoft first.

## Linux (x86-64)

Built on Ubuntu 24.04. It needs the GTK 3 and WebKitGTK 4.1 libraries:

```bash
sudo apt-get install libgtk-3-0t64 libwebkit2gtk-4.1-0
```

Then unpack and run:

```bash
tar -xzf SportsAtlas-*-linux-amd64.tar.gz
```

```bash
./SportsAtlas-*/SportsAtlas
```
